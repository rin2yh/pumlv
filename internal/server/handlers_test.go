package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rin2yh/pumlv/internal/static"
)

func closeResponseBody(t *testing.T, resp *http.Response) {
	t.Helper()
	t.Cleanup(func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	})
}

func newTestServer(t *testing.T, paths []string, exts []string) (*Server, *httptest.Server) {
	t.Helper()
	reg, err := NewRegistry(paths, exts)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	hub := NewHub()
	s := &Server{registry: reg, hub: hub, renderer: NewRenderer()}
	mux := http.NewServeMux()
	s.registerRoutes(mux)
	ts := httptest.NewServer(mux)
	t.Cleanup(func() {
		ts.Close()
		hub.Close()
	})
	return s, ts
}

func TestServer_handleFiles(t *testing.T) {
	dir := t.TempDir()
	puml := filepath.Join(dir, "a.puml")
	if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, ts := newTestServer(t, []string{dir}, []string{".puml"})

	resp, err := http.Get(ts.URL + "/api/files")
	if err != nil {
		t.Fatalf("GET /api/files: %v", err)
	}
	closeResponseBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("unexpected content-type: %q", ct)
	}
	var entries []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		t.Fatalf("decode: %v", err)
	}
	source, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{{"path": filepath.Join(source, "a.puml"), "rel": "a.puml", "name": "a.puml", "source": source}}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries = %v, want %v", entries, want)
	}
}

func TestServer_handleFile(t *testing.T) {
	t.Run("serves an allowed file", func(t *testing.T) {
		dir := t.TempDir()
		puml := filepath.Join(dir, "ok.puml")
		body := []byte("@startuml\nAlice -> Bob\n@enduml\n")
		if err := os.WriteFile(puml, body, 0o600); err != nil {
			t.Fatal(err)
		}
		_, ts := newTestServer(t, []string{dir}, []string{".puml"})

		resp, err := http.Get(ts.URL + "/api/file?path=" + puml)
		if err != nil {
			t.Fatalf("GET /api/file: %v", err)
		}
		closeResponseBody(t, resp)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status: %d", resp.StatusCode)
		}
		got, _ := io.ReadAll(resp.Body)
		if string(got) != string(body) {
			t.Errorf("body mismatch: got %q", got)
		}
	})
	t.Run("missing path returns 400", func(t *testing.T) {
		dir := t.TempDir()
		_, ts := newTestServer(t, []string{dir}, []string{".puml"})
		resp, err := http.Get(ts.URL + "/api/file")
		if err != nil {
			t.Fatalf("GET: %v", err)
		}
		closeResponseBody(t, resp)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", resp.StatusCode)
		}
	})
	t.Run("rejects an unregistered path", func(t *testing.T) {
		dir := t.TempDir()
		puml := filepath.Join(dir, "in.puml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(t.TempDir(), "out.puml")
		if err := os.WriteFile(outside, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, ts := newTestServer(t, []string{dir}, []string{".puml"})

		resp, err := http.Get(ts.URL + "/api/file?path=" + outside)
		if err != nil {
			t.Fatalf("GET: %v", err)
		}
		closeResponseBody(t, resp)
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", resp.StatusCode)
		}
	})
	t.Run("missing file returns 404", func(t *testing.T) {
		dir := t.TempDir()
		puml := filepath.Join(dir, "ghost.puml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, ts := newTestServer(t, []string{dir}, []string{".puml"})
		if err := os.Remove(puml); err != nil {
			t.Fatal(err)
		}
		resp, err := http.Get(ts.URL + "/api/file?path=" + puml)
		if err != nil {
			t.Fatalf("GET: %v", err)
		}
		closeResponseBody(t, resp)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", resp.StatusCode)
		}
	})
	t.Run("serves an extracted Markdown diagram", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "diagram.MD")
		if err := os.WriteFile(path, []byte("# Diagram\n```puml\nAlice -> Bob\n```\n```wsd\nBob -> Alice\n```\nprose"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, ts := newTestServer(t, []string{path}, []string{".md"})
		resp, err := http.Get(ts.URL + "/api/file?path=" + url.QueryEscape(path))
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK || string(data) != "@startuml\nAlice -> Bob\n@enduml\n" {
			t.Fatalf("status %d, body %q", resp.StatusCode, data)
		}
	})
	t.Run("Markdown diagram API", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "diagrams.md")
		if err := os.WriteFile(path, []byte("```puml\ntitle First\nAlice -> Bob: First\n```\n\n```puml\nBob -> Alice: Second\n```\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, ts := newTestServer(t, []string{path}, []string{".md"})
		resp, err := http.Get(ts.URL + "/api/files")
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		var files []struct {
			Diagrams []MarkdownDiagram `json:"diagrams"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
			t.Fatal(err)
		}
		if len(files) != 1 || len(files[0].Diagrams) != 2 {
			t.Fatalf("files=%+v", files)
		}
		if files[0].Diagrams[0].Line != 1 || files[0].Diagrams[0].Title != "First" || files[0].Diagrams[1].Line != 6 {
			t.Fatalf("diagrams=%+v", files[0].Diagrams)
		}
		for _, tt := range []struct {
			query    string
			status   int
			contains string
		}{
			{"", 200, "First"}, {"&line=1", 200, "First"}, {"&line=6", 200, "Second"}, {"&line=2", 404, ""}, {"&line=-1", 400, ""}, {"&line=no", 400, ""}, {"&line=", 400, ""},
		} {
			t.Run(tt.query, func(t *testing.T) {
				resp, err := http.Get(ts.URL + "/api/file?path=" + url.QueryEscape(path) + tt.query)
				if err != nil {
					t.Fatal(err)
				}
				closeResponseBody(t, resp)
				data, _ := io.ReadAll(resp.Body)
				if resp.StatusCode != tt.status || !strings.Contains(string(data), tt.contains) {
					t.Fatalf("status=%d body=%q", resp.StatusCode, data)
				}
				if tt.status == 200 && strings.Contains(string(data), "First") && strings.Contains(string(data), "Second") {
					t.Fatal("returned multiple diagrams")
				}
			})
		}
	})
	t.Run("Markdown APIs use the Registry snapshot and only update the changed file", func(t *testing.T) {
		dir := t.TempDir()
		first, other := filepath.Join(dir, "first.md"), filepath.Join(dir, "other.md")
		write := func(path, content string) {
			t.Helper()
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write(first, "```puml\ntitle Initial\nAlice -> Bob: Initial\n```\n")
		write(other, "```puml\ntitle Other\nBob -> Alice: Other\n```\n")
		s, ts := newTestServer(t, []string{dir}, []string{".md"})
		var reads []string
		s.registry.readFile = func(path string) ([]byte, error) { reads = append(reads, path); return os.ReadFile(path) }
		get := func(path string, status int) string {
			t.Helper()
			resp, err := http.Get(ts.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			closeResponseBody(t, resp)
			data, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != status {
				t.Fatalf("GET %s: status=%d body=%s", path, resp.StatusCode, data)
			}
			return string(data)
		}
		list := func() []FileEntry {
			t.Helper()
			var entries []FileEntry
			if err := json.Unmarshal([]byte(get("/api/files", 200)), &entries); err != nil {
				t.Fatal(err)
			}
			return entries
		}
		source := func(path string, line int) string {
			t.Helper()
			return get("/api/file?"+url.Values{"path": {path}, "line": {strconv.Itoa(line)}}.Encode(), 200)
		}
		write(first, "# Moved\n\n```puml\ntitle Updated\nAlice -> Bob: Updated\n```\n")
		write(other, "```puml\ntitle Unpublished\nBob -> Alice: Unpublished\n```\n")
		for range 3 {
			entries := list()
			if len(entries) != 2 || entries[0].Diagrams[0].Line != 1 || entries[0].Diagrams[0].Title != "Initial" {
				t.Fatalf("unexpected snapshot: %+v", entries)
			}
			if got := source(first, 1); !strings.Contains(got, "Initial") {
				t.Fatalf("source=%q", got)
			}
		}
		if len(reads) != 0 {
			t.Fatalf("API requests read Markdown: %v", reads)
		}
		changed, err := s.registry.Update(first)
		if err != nil || !changed {
			t.Fatalf("Update=%v,%v", changed, err)
		}
		if !reflect.DeepEqual(reads, []string{first}) {
			t.Fatalf("read %v, want only %s", reads, first)
		}
		entries := list()
		if entries[0].Diagrams[0].Line != 3 || entries[0].Diagrams[0].Title != "Updated" || entries[1].Diagrams[0].Title != "Other" {
			t.Fatalf("unexpected updated snapshot: %+v", entries)
		}
		if got := source(first, 3); !strings.Contains(got, "Updated") {
			t.Fatalf("source=%q", got)
		}
		if got := source(other, 1); !strings.Contains(got, "Other") {
			t.Fatalf("unrelated source changed: %q", got)
		}
		get("/api/file?path="+url.QueryEscape(first)+"&line=1", 404)
		if !reflect.DeepEqual(reads, []string{first}) {
			t.Fatalf("API reparsed Markdown: %v", reads)
		}

		before, _ := s.registry.lookup(first)
		s.registry.readFile = func(string) ([]byte, error) { return nil, os.ErrPermission }
		if _, err := s.registry.Update(first); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("Update=%v", err)
		}
		after, _ := s.registry.lookup(first)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("failed update replaced the cached entry")
		}
		if list()[0].Diagrams[0].Title != "Updated" || !strings.Contains(source(first, 3), "Updated") {
			t.Fatal("APIs diverged after read failure")
		}
		s.registry.readFile = os.ReadFile

		write(first, "# No diagrams\n")
		if changed, err := s.registry.Update(first); err != nil || !changed {
			t.Fatalf("Update=%v,%v", changed, err)
		}
		if len(list()) != 1 {
			t.Fatal("removed diagrams remain listed")
		}
		get("/api/file?path="+url.QueryEscape(first), 403)
		write(first, "```puml\nAlice -> Bob: Restored\n```\n")
		if changed, err := s.registry.addPath(first, nil); err != nil || !changed {
			t.Fatalf("addPath=%v,%v", changed, err)
		}
		if len(list()) != 2 || !strings.Contains(source(first, 1), "Restored") {
			t.Fatal("restored diagrams missing")
		}
		s.registry.removePath(first)
		get("/api/file?path="+url.QueryEscape(first), 403)
		if len(list()) != 1 {
			t.Fatal("deleted file remains listed")
		}
	})
	t.Run("explains each refusal", func(t *testing.T) {
		dir := t.TempDir()
		md := filepath.Join(dir, "in.md")
		if err := os.WriteFile(md, []byte("```puml\nAlice -> Bob\n```\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(t.TempDir(), "out.md")
		if err := os.WriteFile(outside, []byte("```puml\nAlice -> Bob\n```\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, ts := newTestServer(t, []string{dir}, []string{".md"})
		for _, tt := range []struct {
			name   string
			query  string
			status int
			body   string
		}{
			{"no path", "", http.StatusBadRequest, "path is required\n"},
			{"unregistered path", "?path=" + url.QueryEscape(outside), http.StatusForbidden, "file not allowed\n"},
			{"line zero", "?path=" + url.QueryEscape(md) + "&line=0", http.StatusBadRequest, "invalid diagram line\n"},
			{"line without a block", "?path=" + url.QueryEscape(md) + "&line=2", http.StatusNotFound, "PlantUML block not found\n"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				resp, err := http.Get(ts.URL + "/api/file" + tt.query)
				if err != nil {
					t.Fatal(err)
				}
				closeResponseBody(t, resp)
				body, _ := io.ReadAll(resp.Body)
				if resp.StatusCode != tt.status || string(body) != tt.body {
					t.Errorf("status %d, body %q; want %d, %q", resp.StatusCode, body, tt.status, tt.body)
				}
			})
		}
	})
	t.Run("serves a diagram that looks like HTML as plain text", func(t *testing.T) {
		puml := filepath.Join(t.TempDir(), "page.puml")
		if err := os.WriteFile(puml, []byte("<html><body>\n@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, ts := newTestServer(t, []string{puml}, []string{".puml"})
		resp, err := http.Get(ts.URL + "/api/file?path=" + url.QueryEscape(puml))
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		if got, want := resp.Header.Get("Content-Type"), "text/plain; charset=utf-8"; got != want {
			t.Errorf("Content-Type = %q, want %q", got, want)
		}
	})
	t.Run("reports a path that cannot be made absolute", func(t *testing.T) {
		_, ts := newTestServer(t, []string{t.TempDir()}, []string{".puml"})
		gone := filepath.Join(t.TempDir(), "gone")
		if err := os.Mkdir(gone, 0o700); err != nil {
			t.Fatal(err)
		}
		t.Chdir(gone)
		if err := os.Remove(gone); err != nil {
			t.Skip(err)
		}
		if _, err := os.Getwd(); err == nil {
			t.Skip("the working directory is known although it was removed")
		}
		resp, err := http.Get(ts.URL + "/api/file?path=a.puml")
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusBadRequest || len(body) == 0 {
			t.Errorf("status %d, body %q; want 400 and the reason", resp.StatusCode, body)
		}
	})
}

func TestServer_handleEvents(t *testing.T) {
	dir := t.TempDir()
	s, ts := newTestServer(t, []string{dir}, []string{".puml"})

	resp, err := http.Get(ts.URL + "/api/events")
	if err != nil {
		t.Fatalf("GET /api/events: %v", err)
	}
	closeResponseBody(t, resp)
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Errorf("unexpected content-type: %q", ct)
	}

	br := bufio.NewReader(resp.Body)
	gotHello := waitForEvent(t, br, sseEventWait{name: "hello", timeout: 2 * time.Second})
	if !gotHello {
		t.Fatal("did not receive hello event")
	}

	s.hub.Broadcast(Event{Name: "changed", Data: map[string]string{"path": "/x.puml"}})
	gotChanged := waitForEvent(t, br, sseEventWait{name: "changed", timeout: 2 * time.Second})
	if !gotChanged {
		t.Fatal("did not receive changed event")
	}

	t.Run("sets the headers of an event stream and unsubscribes", func(t *testing.T) {
		s, _ := newTestServer(t, []string{t.TempDir()}, []string{".puml"})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		rec := httptest.NewRecorder()
		s.handleEvents(rec, httptest.NewRequest(http.MethodGet, "/api/events", nil).WithContext(ctx))
		want := http.Header{"Content-Type": {"text/event-stream"}, "Cache-Control": {"no-cache"}, "Connection": {"keep-alive"}, "X-Accel-Buffering": {"no"}}
		if got := rec.Header(); !reflect.DeepEqual(got, want) {
			t.Errorf("headers = %v, want %v", got, want)
		}
		if got, want := rec.Body.String(), "event: hello\ndata: {}\n\n"; got != want {
			t.Errorf("body = %q, want %q", got, want)
		}
		s.hub.mu.Lock()
		clients := len(s.hub.clients)
		s.hub.mu.Unlock()
		if clients != 0 {
			t.Errorf("%d subscribers remain after the request ended", clients)
		}
	})
	t.Run("refuses a writer that cannot stream", func(t *testing.T) {
		s, _ := newTestServer(t, []string{t.TempDir()}, []string{".puml"})
		w := &plainWriter{header: http.Header{}}
		s.handleEvents(w, httptest.NewRequest(http.MethodGet, "/api/events", nil))
		if w.status != http.StatusInternalServerError || w.body.String() != "streaming unsupported\n" {
			t.Errorf("status %d, body %q; want 500, %q", w.status, w.body.String(), "streaming unsupported\n")
		}
	})
	t.Run("stops when the hello cannot be written", func(t *testing.T) {
		s, _ := newTestServer(t, []string{t.TempDir()}, []string{".puml"})
		w := &streamWriter{header: http.Header{}, failFrom: 1}
		if !eventsReturn(t, func(r *http.Request) { s.handleEvents(w, r) }, nil) {
			t.Fatal("the handler kept running")
		}
		if w.flushes != 0 {
			t.Errorf("flushed %d times after the failed write", w.flushes)
		}
	})
	t.Run("stops when the hub closes", func(t *testing.T) {
		s, _ := newTestServer(t, []string{t.TempDir()}, []string{".puml"})
		s.hub.Close()
		w := &streamWriter{header: http.Header{}}
		if !eventsReturn(t, func(r *http.Request) { s.handleEvents(w, r) }, nil) {
			t.Fatal("the handler kept running")
		}
		if w.writes != 1 {
			t.Errorf("wrote %d times, want only the hello", w.writes)
		}
	})
	t.Run("stops when an event cannot be written", func(t *testing.T) {
		s, _ := newTestServer(t, []string{t.TempDir()}, []string{".puml"})
		w := &streamWriter{header: http.Header{}, failFrom: 2}
		broadcast := func() {
			for range 200 {
				s.hub.mu.Lock()
				clients := len(s.hub.clients)
				s.hub.mu.Unlock()
				if clients == 1 {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			s.hub.Broadcast(Event{Name: "changed", Data: 1})
		}
		if !eventsReturn(t, func(r *http.Request) { s.handleEvents(w, r) }, broadcast) {
			t.Fatal("the handler kept running")
		}
	})
	t.Run("skips an event that cannot be encoded and keeps streaming", func(t *testing.T) {
		s, ts := newTestServer(t, []string{t.TempDir()}, []string{".puml"})
		resp, err := http.Get(ts.URL + "/api/events")
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		br := bufio.NewReader(resp.Body)
		if !waitForEvent(t, br, sseEventWait{name: "hello", timeout: 2 * time.Second}) {
			t.Fatal("did not receive hello event")
		}
		s.hub.Broadcast(Event{Name: "broken", Data: make(chan int)})
		s.hub.Broadcast(Event{Name: "first", Data: 1})
		s.hub.Broadcast(Event{Name: "second", Data: 2})
		var got strings.Builder
		for range 8 {
			line, err := br.ReadString('\n')
			if err != nil {
				t.Fatalf("the stream ended after %q: %v", got.String(), err)
			}
			got.WriteString(line)
		}
		if want := "data: {}\n\nevent: first\ndata: 1\n\nevent: second\ndata: 2\n\n"; got.String() != want {
			t.Errorf("stream = %q, want %q", got.String(), want)
		}
	})
}

type plainWriter struct {
	header http.Header
	status int
	body   strings.Builder
}

func (w *plainWriter) Header() http.Header { return w.header }

func (w *plainWriter) WriteHeader(status int) { w.status = status }

func (w *plainWriter) Write(p []byte) (int, error) { return w.body.Write(p) }

type streamWriter struct {
	header   http.Header
	failFrom int
	writes   int
	flushes  int
}

func (w *streamWriter) Header() http.Header { return w.header }

func (w *streamWriter) WriteHeader(int) {}

func (w *streamWriter) Flush() { w.flushes++ }

func (w *streamWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.failFrom > 0 && w.writes >= w.failFrom {
		return 0, errors.New("connection lost")
	}
	return len(p), nil
}

func eventsReturn(t *testing.T, handle func(*http.Request), whileOpen func()) bool {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handle(httptest.NewRequest(http.MethodGet, "/api/events", nil).WithContext(ctx))
	}()
	if whileOpen != nil {
		whileOpen()
	}
	select {
	case <-done:
		return true
	case <-time.After(2 * time.Second):
		cancel()
		<-done
		return false
	}
}

type sseEventWait struct {
	name    string
	timeout time.Duration
}

func waitForEvent(t *testing.T, br *bufio.Reader, want sseEventWait) bool {
	t.Helper()
	deadline := time.Now().Add(want.timeout)
	for time.Now().Before(deadline) {
		line, err := br.ReadString('\n')
		if err != nil {
			return false
		}
		if strings.TrimSpace(line) == "event: "+want.name {
			return true
		}
	}
	return false
}

func TestServer_handleStatic(t *testing.T) {
	t.Run("serves index", func(t *testing.T) {
		dir := t.TempDir()
		_, ts := newTestServer(t, []string{dir}, []string{".puml"})

		resp, err := http.Get(ts.URL + "/")
		if err != nil {
			t.Fatalf("GET /: %v", err)
		}
		closeResponseBody(t, resp)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		body, _ := io.ReadAll(resp.Body)
		lower := strings.ToLower(string(body))
		if !strings.Contains(lower, "<!doctype html") && !strings.Contains(lower, "<html") {
			snippet := string(body)
			if len(snippet) > 200 {
				snippet = snippet[:200] + "..."
			}
			t.Errorf("expected HTML body, got: %q", snippet)
		}
	})
	for _, tt := range []struct {
		name, path string
		want       int
	}{
		{"missing asset returns 404", "/assets/does-not-exist.js", http.StatusNotFound},
		{"SPA fallback", "/some/spa/route", http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			_, ts := newTestServer(t, []string{dir}, []string{".puml"})

			resp, err := http.Get(ts.URL + tt.path)
			if err != nil {
				t.Fatalf("GET: %v", err)
			}
			closeResponseBody(t, resp)
			if resp.StatusCode != tt.want {
				t.Fatalf("GET %s = %d, want %d", tt.path, resp.StatusCode, tt.want)
			}
		})
	}
	t.Run("serves an embedded asset", func(t *testing.T) {
		var asset string
		err := fs.WalkDir(static.Frontend, "dist", func(path string, d fs.DirEntry, err error) error {
			if err == nil && asset == "" && !d.IsDir() && filepath.Ext(path) != "" && d.Name() != "index.html" {
				asset = path
			}
			return err
		})
		if err != nil || asset == "" {
			t.Fatalf("no embedded asset to request: %v", err)
		}
		want, err := static.Frontend.ReadFile(asset)
		if err != nil {
			t.Fatal(err)
		}
		_, ts := newTestServer(t, []string{t.TempDir()}, []string{".puml"})
		resp, err := http.Get(ts.URL + strings.TrimPrefix(asset, "dist"))
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		got, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK || string(got) != string(want) {
			t.Errorf("GET %s: status %d and %d bytes, want 200 and the %d embedded bytes", asset, resp.StatusCode, len(got), len(want))
		}
	})
}

func TestServer_handleRender(t *testing.T) {
	dir := t.TempDir()
	puml := filepath.Join(dir, "a.puml")
	if err := os.WriteFile(puml, []byte("@startuml\nAlice -> Bob\n@enduml\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	md := filepath.Join(dir, "b.md")
	if err := os.WriteFile(md, []byte("```plantuml\nCarol -> Dave\n```\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "part.iuml"), []byte("participant Included\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	including := filepath.Join(dir, "c.puml")
	if err := os.WriteFile(including, []byte("@startuml\n!include part.iuml\n@enduml\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, ts := newTestServer(t, []string{dir}, []string{".puml", ".md"})

	t.Run("reports a failed render", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "removed")
		md := filepath.Join(dir, "a.md")
		writeRegistryFile(t, md)
		s, ts := newTestServer(t, []string{dir}, []string{".md"})
		s.registry.files[md] = FileEntry{Path: md, Source: dir, Diagrams: []MarkdownDiagram{{Line: 1, Source: []byte("@startuml\n@enduml\n")}}}
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		resp, err := http.Get(ts.URL + "/api/render?path=" + url.QueryEscape(md))
		if err != nil {
			t.Fatal(err)
		}
		closeResponseBody(t, resp)
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusInternalServerError || !strings.Contains(string(body), "puml: ") {
			t.Errorf("got %d %q, want 500 and the reason", resp.StatusCode, body)
		}
	})

	tests := map[string]struct {
		path   string
		status int
		want   string
	}{
		"file":         {puml, http.StatusOK, "Alice"},
		"markdown":     {md, http.StatusOK, "Carol"},
		"include":      {including, http.StatusOK, ">Included<"},
		"unregistered": {filepath.Join(dir, "x.puml"), http.StatusForbidden, "file not allowed\n"},
		"no path":      {"", http.StatusBadRequest, "path is required\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			resp, err := http.Get(ts.URL + "/api/render?path=" + url.QueryEscape(tt.path))
			if err != nil {
				t.Fatal(err)
			}
			closeResponseBody(t, resp)
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tt.status || !strings.Contains(string(body), tt.want) {
				t.Errorf("got %d %.200s, want %d with %q", resp.StatusCode, body, tt.status, tt.want)
			}
			if tt.status != http.StatusOK && string(body) != tt.want {
				t.Errorf("body = %q, want only %q", body, tt.want)
			}
			got := []string{resp.Header.Get("Content-Type"), resp.Header.Get("Cache-Control"), resp.Header.Get("Content-Security-Policy")}
			want := []string{"image/svg+xml", "no-store", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:"}
			if tt.status == http.StatusOK && !reflect.DeepEqual(got, want) {
				t.Errorf("headers = %q, want %q", got, want)
			}
		})
	}
}

func TestServer_readSource(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "a.md")
	if err := os.WriteFile(md, []byte("```plantuml\nAlice -> Bob\n```\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(dir, "gone.puml")
	writeRegistryFile(t, gone)
	s, _ := newTestServer(t, []string{dir}, []string{".puml", ".md"})
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(dir, "empty.md")
	s.registry.files[empty] = FileEntry{Path: empty}

	tests := map[string]struct {
		path, line string
		status     int
		want       string
	}{
		"first diagram":     {md, "", http.StatusOK, ""},
		"diagram by line":   {md, "&line=1", http.StatusOK, ""},
		"no path":           {"", "", http.StatusBadRequest, "path is required\n"},
		"unregistered":      {filepath.Join(dir, "x.puml"), "", http.StatusForbidden, "file not allowed\n"},
		"removed file":      {gone, "", http.StatusNotFound, ""},
		"no diagram":        {empty, "", http.StatusNotFound, "no PlantUML block\n"},
		"line zero":         {md, "&line=0", http.StatusBadRequest, "invalid diagram line\n"},
		"line out of range": {md, "&line=99999999999999999999", http.StatusBadRequest, "invalid diagram line\n"},
		"other line":        {md, "&line=2", http.StatusNotFound, "PlantUML block not found\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			data, entry, ok := s.readSource(w, httptest.NewRequest(http.MethodGet, "/?path="+url.QueryEscape(tt.path)+tt.line, nil))
			if want := tt.status == http.StatusOK; ok != want || (len(data) > 0) != want || (entry.Path != "") != want {
				t.Errorf("readSource = %q, %+v, %v", data, entry, ok)
			}
			if w.Code != tt.status || !strings.HasSuffix(w.Body.String(), tt.want) {
				t.Errorf("response = %d %q, want %d %q", w.Code, w.Body, tt.status, tt.want)
			}
		})
	}
}
