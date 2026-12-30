//go:build unix

package cmd

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// serveResult is what one run of the root command left behind.
type serveResult struct {
	err    error
	stderr string
	// opened is the URL handed to the browser, empty if none was started.
	opened string
	// files is the status of GET /api/files while the server was up.
	files int
}

// fakeBrowser puts a browser command on PATH that records the URL it is given.
func fakeBrowser(t *testing.T) (opened string) {
	t.Helper()
	bin := t.TempDir()
	opened = filepath.Join(t.TempDir(), "opened")
	script := "#!/bin/sh\nprintf %s \"$1\" > '" + opened + "'\n"
	for _, name := range []string{"xdg-open", "open"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	return opened
}

func diagramDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.puml"), []byte("@startuml\n@enduml\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// serve runs the root command and, once it listens, calls whileUp with the
// address and then ends it with SIGTERM.
func serve(t *testing.T, args []string, whileUp func(addr string)) serveResult {
	t.Helper()
	stderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	defer func() { os.Stderr = stderr }()

	var res serveResult
	var out strings.Builder
	read := make(chan struct{})
	go func() {
		defer close(read)
		lines := bufio.NewReader(r)
		for {
			line, err := lines.ReadString('\n')
			out.WriteString(line)
			if _, addr, ok := strings.Cut(line, "http://"); ok && strings.Contains(line, "listening on") {
				addr = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(addr), "\x1b[0m"))
				if resp, err := http.Get("http://" + addr + "/api/files"); err == nil {
					res.files = resp.StatusCode
					_ = resp.Body.Close()
				}
				if whileUp != nil {
					whileUp(addr)
				}
				_ = syscall.Kill(syscall.Getpid(), syscall.SIGTERM)
			}
			if err != nil {
				return
			}
		}
	}()

	resetFlags(t)
	rootCmd.SetArgs(args)
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	res.err = Execute()
	_ = w.Close()
	<-read
	res.stderr = out.String()
	return res
}

// Tests do not run on a terminal, so the line has styles but no colors.
func TestRootServesUntilSignal(t *testing.T) {
	opened := fakeBrowser(t)
	res := serve(t, []string{"--no-open=false", "--host", "127.0.0.1", "--port", "0", diagramDir(t)}, nil)
	if res.err != nil {
		t.Fatalf("Execute: %v", res.err)
	}
	if res.files != http.StatusOK {
		t.Errorf("GET /api/files while serving: status %d, want 200", res.files)
	}
	url, err := os.ReadFile(opened)
	if err != nil {
		t.Fatalf("the browser was not started: %v", err)
	}
	port, ok := strings.CutPrefix(string(url), "http://127.0.0.1:")
	if _, err := strconv.Atoi(port); !ok || err != nil {
		t.Errorf("browser opened %q, want the address of the server", url)
	}
	want := "\x1b[;1mpumlv\x1b[0m listening on \x1b[;4m" + string(url) + "\x1b[0m\nshutting down...\n"
	if res.stderr != want {
		t.Errorf("stderr = %q, want %q", res.stderr, want)
	}
}

func TestRootNoOpenStartsNoBrowser(t *testing.T) {
	opened := fakeBrowser(t)
	res := serve(t, []string{"--no-open", "--host", "127.0.0.1", "--port", "0", diagramDir(t)}, nil)
	if res.err != nil {
		t.Fatalf("Execute: %v", res.err)
	}
	if url, err := os.ReadFile(opened); err == nil {
		t.Errorf("the browser was started with %q", url)
	}
	if strings.Contains(res.stderr, "browser") {
		t.Errorf("stderr mentions the browser: %q", res.stderr)
	}
}

func TestRootReportsBrowserFailure(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	res := serve(t, []string{"--no-open=false", "--host", "127.0.0.1", "--port", "0", diagramDir(t)}, nil)
	if res.err != nil {
		t.Fatalf("Execute: %v", res.err)
	}
	if res.files != http.StatusOK {
		t.Errorf("GET /api/files while serving: status %d, want 200", res.files)
	}
	_, rest, _ := strings.Cut(res.stderr, "\n")
	notice, rest, _ := strings.Cut(rest, "\n")
	if !strings.HasPrefix(notice, "failed to open browser: ") || len(notice) == len("failed to open browser: ") {
		t.Errorf("second line = %q, want why the browser did not open", notice)
	}
	if rest != "shutting down...\n" {
		t.Errorf("after the notice: %q, want the shutdown notice", rest)
	}
}

func TestRootFailsBeforeListening(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	_, port, _ := net.SplitHostPort(busy.Addr().String())

	for name, args := range map[string][]string{
		"missing path": {"--no-open", "--host", "127.0.0.1", "--port", "0", filepath.Join(t.TempDir(), "nope")},
		"port in use":  {"--no-open", "--host", "127.0.0.1", "--port", port, diagramDir(t)},
	} {
		t.Run(name, func(t *testing.T) {
			res := serve(t, args, nil)
			if res.err == nil {
				t.Error("Execute returned no error")
			}
			if res.stderr != "" {
				t.Errorf("stderr = %q, want nothing", res.stderr)
			}
		})
	}
}

// A connection that never sends a request keeps the server from shutting down
// in time.
func TestRootReturnsShutdownError(t *testing.T) {
	var idle net.Conn
	defer func() {
		if idle != nil {
			_ = idle.Close()
		}
	}()
	res := serve(t, []string{"--no-open", "--host", "127.0.0.1", "--port", "0", diagramDir(t)}, func(addr string) {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Errorf("dial %s: %v", addr, err)
			return
		}
		idle = conn
		// The server has to see the connection before it shuts down.
		if resp, err := http.Get("http://" + addr + "/api/files"); err == nil {
			_ = resp.Body.Close()
		}
	})
	if res.err == nil {
		t.Fatal("Execute returned no error although the server could not shut down")
	}
	if !bytes.Contains([]byte(res.stderr), []byte("shutting down...\n")) {
		t.Errorf("stderr = %q, want the shutdown notice", res.stderr)
	}
}
