package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/k1LoW/donegroup"
)

func TestNew(t *testing.T) {
	t.Run("fills the default host and builds the Registry", func(t *testing.T) {
		dir := t.TempDir()
		puml := filepath.Join(dir, "a.puml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()

		srv, err := New(ctx, Options{Paths: []string{dir}, Exts: []string{".puml"}})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if srv.opts.Host != "127.0.0.1" {
			t.Errorf("default host: got %q want 127.0.0.1", srv.opts.Host)
		}
		if srv.registry == nil || srv.watcher == nil || srv.hub == nil || srv.httpd == nil {
			t.Errorf("expected all internal fields populated")
		}
		if got := len(srv.registry.List()); got != 1 {
			t.Errorf("expected 1 registered file, got %d", got)
		}
	})
	t.Run("returns an error for a missing path", func(t *testing.T) {
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()
		_, err := New(ctx, Options{Paths: []string{filepath.Join(t.TempDir(), "nope")}, Exts: []string{".puml"}})
		if err == nil {
			t.Fatal("expected error for missing path")
		}
	})
	t.Run("keeps the given host and limits how long headers may take", func(t *testing.T) {
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()
		srv, err := New(ctx, Options{Paths: []string{t.TempDir()}, Host: "localhost", Exts: []string{".puml"}})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if srv.opts.Host != "localhost" {
			t.Errorf("host = %q, want localhost", srv.opts.Host)
		}
		if want := 5 * time.Second; srv.httpd.ReadHeaderTimeout != want {
			t.Errorf("ReadHeaderTimeout = %v, want %v", srv.httpd.ReadHeaderTimeout, want)
		}
	})
}

func TestServer_Start(t *testing.T) {
	dir := t.TempDir()
	puml := filepath.Join(dir, "a.puml")
	if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := donegroup.WithCancel(context.Background())
	srv, err := New(ctx, Options{Paths: []string{dir}, Host: "127.0.0.1", Port: 0, Exts: []string{".puml"}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	addr, err := srv.Start(ctx)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Errorf("unexpected addr: %q", addr)
	}

	resp, err := httpGetWithRetry(t, "http://"+addr+"/api/files", 2*time.Second)
	if err != nil {
		t.Fatalf("GET /api/files: %v", err)
	}
	closeResponseBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status: %d", resp.StatusCode)
	}
	var entries []FileEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("expected 1 entry, got %d", len(entries))
	}

	cancel()
	if err := donegroup.Wait(ctx); err != nil {
		t.Fatalf("Wait: %v", err)
	}

	client := &http.Client{Timeout: 200 * time.Millisecond}
	if _, err := client.Get("http://" + addr + "/api/files"); err == nil {
		t.Error("expected connection to fail after shutdown")
	}

	t.Run("fails when the port is taken", func(t *testing.T) {
		busy, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = busy.Close() }()
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()
		srv, err := New(ctx, Options{Paths: []string{t.TempDir()}, Port: busy.Addr().(*net.TCPAddr).Port, Exts: []string{".puml"}})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if addr, err := srv.Start(ctx); err == nil || addr != "" {
			t.Errorf("Start = %q, %v; want no address and an error", addr, err)
		}
	})
	t.Run("frees the port when the watcher cannot start", func(t *testing.T) {
		free, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := free.Addr().(*net.TCPAddr).Port
		if err := free.Close(); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()
		srv, err := New(ctx, Options{Paths: []string{t.TempDir()}, Port: port, Exts: []string{".puml"}})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if err := srv.watcher.Close(); err != nil {
			t.Fatal(err)
		}
		if addr, err := srv.Start(ctx); !errors.Is(err, fsnotify.ErrClosed) || addr != "" {
			t.Errorf("Start = %q, %v; want no address and %v", addr, err, fsnotify.ErrClosed)
		}
		again, err := net.Listen("tcp", free.Addr().String())
		if err != nil {
			t.Fatalf("the port is still taken: %v", err)
		}
		_ = again.Close()
	})
	t.Run("ends event streams and the watcher on shutdown", func(t *testing.T) {
		logged := captureLog(t)
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()
		srv, err := New(ctx, Options{Paths: []string{t.TempDir()}, Exts: []string{".puml"}})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		addr, err := srv.Start(ctx)
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		resp, err := httpGetWithRetry(t, "http://"+addr+"/api/events", 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		br := bufio.NewReader(resp.Body)
		if !waitForEvent(t, br, sseEventWait{name: "hello", timeout: 2 * time.Second}) {
			t.Fatal("did not receive hello event")
		}
		began := time.Now()
		cancel()
		if err := donegroup.Wait(ctx); err != nil {
			t.Errorf("Wait: %v", err)
		}
		if took := time.Since(began); took > 2*time.Second {
			t.Errorf("shutdown took %v although the only connection was an event stream", took)
		}
		srv.watcher.mu.Lock()
		closed := srv.watcher.closed
		srv.watcher.mu.Unlock()
		if !closed {
			t.Error("the watcher is still open")
		}
		if logged.Len() != 0 {
			t.Errorf("logged %q", logged.String())
		}
	})
	t.Run("gives up the shutdown after 3 seconds", func(t *testing.T) {
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()
		srv, err := New(ctx, Options{Paths: []string{t.TempDir()}, Exts: []string{".puml"}})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		addr, err := srv.Start(ctx)
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		resp, err := httpGetWithRetry(t, "http://"+addr+"/api/files", 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		idle, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = idle.Close() }()
		began := time.Now()
		cancel()
		if err := donegroup.Wait(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Wait = %v, want %v", err, context.DeadlineExceeded)
		}
		if took := time.Since(began); took < 2500*time.Millisecond || took > 3500*time.Millisecond {
			t.Errorf("shutdown gave up after %v, want 3s", took)
		}
	})
}

func httpGetWithRetry(t *testing.T, url string, total time.Duration) (*http.Response, error) {
	t.Helper()
	deadline := time.Now().Add(total)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		time.Sleep(20 * time.Millisecond)
	}
	return nil, lastErr
}
