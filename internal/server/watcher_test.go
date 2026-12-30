package server

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/k1LoW/donegroup"
)

func newTestWatcher(t *testing.T, dir string, exts []string) (*Watcher, *Hub, context.CancelFunc) {
	t.Helper()
	reg, err := NewRegistry([]string{dir}, exts)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	hub := NewHub()
	w, err := NewWatcher(reg, hub)
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	ctx, cancel := donegroup.WithCancel(context.Background())
	if err := w.Start(ctx); err != nil {
		cancel()
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		_ = w.Close()
		hub.Close()
	})
	return w, hub, cancel
}

type watcherEventWait struct {
	name    string
	timeout time.Duration
}

func recv(t *testing.T, ch chan Event, want watcherEventWait) (Event, bool) {
	t.Helper()
	deadline := time.After(want.timeout)
	for {
		select {
		case ev, ok := <-ch:
			if !ok {
				return Event{}, false
			}
			if ev.Name == want.name {
				return ev, true
			}
		case <-deadline:
			return Event{}, false
		}
	}
}

func newIdleWatcher(t *testing.T, path string, exts []string) *Watcher {
	t.Helper()
	reg, err := NewRegistry([]string{path}, exts)
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	w, err := NewWatcher(reg, NewHub())
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	t.Cleanup(func() {
		_ = w.Close()
		w.hub.Close()
	})
	return w
}

func pendingPaths(w *Watcher) []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	var paths []string
	for path := range w.pending {
		paths = append(paths, path)
	}
	return paths
}

func retryDelays(w *Watcher) map[string]time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	delays := map[string]time.Duration{}
	for path, retry := range w.retries {
		delays[path] = retry.delay
	}
	return delays
}

func nextEvent(t *testing.T, ch chan Event) string {
	t.Helper()
	select {
	case ev := <-ch:
		return ev.Name
	case <-time.After(2 * time.Second):
		return ""
	}
}

type syncBuffer struct {
	mu   sync.Mutex
	text strings.Builder
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.String()
}

func TestNewWatcher(t *testing.T) {
	t.Run("fails when a source cannot be watched", func(t *testing.T) {
		folder := filepath.Join(t.TempDir(), "folder")
		writeRegistryFile(t, filepath.Join(folder, "a.puml"))
		reg, err := NewRegistry([]string{filepath.Join(folder, "a.puml")}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(folder); err != nil {
			t.Fatal(err)
		}
		if w, err := NewWatcher(reg, NewHub()); err == nil || w != nil {
			t.Errorf("NewWatcher = %v, %v; want no watcher and an error", w, err)
		}
	})
}

func TestWatcher_addSource(t *testing.T) {
	root := t.TempDir()
	writeRegistryFile(t, filepath.Join(root, "a.puml"))
	writeRegistryFile(t, filepath.Join(root, "sub", "b.puml"))
	w := newIdleWatcher(t, root, []string{".puml"})
	var watched []string
	w.addWatch = func(path string) error { watched = append(watched, path); return nil }
	for _, tt := range []struct {
		name   string
		source sourceRoot
		want   []string
	}{
		{"directory", sourceRoot{path: root, isDir: true}, []string{root, filepath.Join(root, "sub")}},
		{"file", sourceRoot{path: filepath.Join(root, "a.puml")}, []string{root}},
		{"missing directory", sourceRoot{path: filepath.Join(root, "missing"), isDir: true}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			watched = nil
			if err := w.addSource(tt.source); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(watched, tt.want) {
				t.Errorf("watched %v, want %v", watched, tt.want)
			}
		})
	}
}

func TestWatcher_Start(t *testing.T) {
	t.Run("emits tree on file create", func(t *testing.T) {
		dir := t.TempDir()
		_, hub, _ := newTestWatcher(t, dir, []string{".puml"})
		sub := hub.Subscribe()
		defer hub.Unsubscribe(sub)

		puml := filepath.Join(dir, "new.puml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := recv(t, sub, watcherEventWait{name: "tree", timeout: 2 * time.Second}); !ok {
			t.Fatal("expected tree event for new file")
		}
	})
	t.Run("emits changed on write", func(t *testing.T) {
		dir := t.TempDir()
		puml := filepath.Join(dir, "live.puml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, hub, _ := newTestWatcher(t, dir, []string{".puml"})
		sub := hub.Subscribe()
		defer hub.Unsubscribe(sub)

		if err := os.WriteFile(puml, []byte("@startuml\nA -> B\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		ev, ok := recv(t, sub, watcherEventWait{name: "changed", timeout: 2 * time.Second})
		if !ok {
			t.Fatal("expected changed event after write")
		}
		data, ok := ev.Data.(map[string]string)
		if !ok {
			t.Fatalf("unexpected event payload type: %T", ev.Data)
		}
		if data["path"] != puml {
			t.Errorf("path mismatch: got %q want %q", data["path"], puml)
		}
	})
	t.Run("ignores unmatched extensions", func(t *testing.T) {
		dir := t.TempDir()
		_, hub, _ := newTestWatcher(t, dir, []string{".puml"})
		sub := hub.Subscribe()
		defer hub.Unsubscribe(sub)

		other := filepath.Join(dir, "note.txt")
		if err := os.WriteFile(other, []byte("hi"), 0o600); err != nil {
			t.Fatal(err)
		}
		select {
		case ev := <-sub:
			if ev.Name == "changed" {
				t.Fatalf("did not expect changed event for unmatched extension: %+v", ev)
			}
		case <-time.After(300 * time.Millisecond):
		}
	})
	t.Run("refreshes on delete", func(t *testing.T) {
		dir := t.TempDir()
		puml := filepath.Join(dir, "gone.puml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		w, hub, _ := newTestWatcher(t, dir, []string{".puml"})
		sub := hub.Subscribe()
		defer hub.Unsubscribe(sub)

		if err := os.Remove(puml); err != nil {
			t.Fatal(err)
		}
		if _, ok := recv(t, sub, watcherEventWait{name: "tree", timeout: 2 * time.Second}); !ok {
			t.Fatal("expected tree event after deletion")
		}
		if w.registry.Allowed(puml) {
			t.Error("expected deleted file to be removed from the registry")
		}
	})
	t.Run("recovers partial directory watch and detects edits", func(t *testing.T) {
		const diagram = "```puml\nAlice -> Bob\n```"
		dir := t.TempDir()
		existing := filepath.Join(dir, "existing.md")
		if err := os.WriteFile(existing, []byte(diagram), 0o600); err != nil {
			t.Fatal(err)
		}
		reg, err := NewRegistry([]string{dir}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		var unrelatedReads atomic.Int32
		reg.readFile = func(path string) ([]byte, error) {
			if path == existing {
				unrelatedReads.Add(1)
			}
			return os.ReadFile(path)
		}
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		subtree := filepath.Join(dir, "added")
		deepDir := filepath.Join(subtree, "nested")
		first := filepath.Join(subtree, "first.md")
		deep := filepath.Join(deepDir, "diagram.md")
		staging := filepath.Join(t.TempDir(), "staging")
		if err := os.MkdirAll(filepath.Join(staging, "nested"), 0o700); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{filepath.Join(staging, "first.md"), filepath.Join(staging, "nested", "diagram.md")} {
			if err := os.WriteFile(path, []byte(diagram), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		var failWatch atomic.Bool
		failWatch.Store(true)
		failed := make(chan struct{}, 1)
		w.addWatch = func(path string) error {
			if path == deepDir && failWatch.Load() {
				select {
				case failed <- struct{}{}:
				default:
				}
				return os.ErrPermission
			}
			return w.fsw.Add(path)
		}
		ctx, cancel := donegroup.WithCancel(context.Background())
		t.Cleanup(func() { cancel(); _ = w.Close(); w.hub.Close(); _ = donegroup.Wait(ctx) })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		if err := w.Start(ctx); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(staging, subtree); err != nil {
			t.Fatal(err)
		}
		select {
		case <-failed:
		case <-time.After(2 * time.Second):
			t.Fatal("watch registration failure did not occur")
		}
		if reg.Allowed(first) || reg.Allowed(deep) {
			t.Fatal("partial watch registration published files")
		}
		failWatch.Store(false)
		select {
		case event := <-sub:
			if event.Name != "tree" {
				t.Fatalf("recovery event = %s, want tree", event.Name)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("directory was not recovered automatically")
		}
		if !reg.Allowed(first) || !reg.Allowed(deep) {
			t.Fatal("recovery missed files in the subtree")
		}
		if got := unrelatedReads.Load(); got != 0 {
			t.Fatalf("recovery reread unrelated Markdown %d times", got)
		}
		w.retryPaths(time.Now().Add(time.Hour))
		w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Create})
		assertNoTreeEvent(t, sub)
		if err := os.WriteFile(deep, []byte("```puml\nBob -> Alice\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		select {
		case event := <-sub:
			want := Event{Name: "changed", Data: map[string]string{"path": deep}}
			if !reflect.DeepEqual(event, want) {
				t.Fatalf("edit event = %+v, want %+v", event, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("recovered directory did not detect the edit")
		}
		assertNoTreeEvent(t, sub)
	})
	t.Run("processes Markdown writes during recovery", func(t *testing.T) {
		const diagram = "```puml\nAlice -> Bob\n```"
		dir := t.TempDir()
		subtree := filepath.Join(dir, "recovering")
		slow := filepath.Join(subtree, "slow.md")
		other := filepath.Join(dir, "other.md")
		for _, path := range []string{slow, other} {
			writeRegistryFile(t, path)
			if err := os.WriteFile(path, []byte(diagram), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		reg, err := NewRegistry([]string{dir}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		started := make(chan struct{})
		release := make(chan struct{})
		releaseRead := sync.OnceFunc(func() { close(release) })
		var recoveryReads atomic.Int32
		reg.readFile = func(path string) ([]byte, error) {
			if path == slow && recoveryReads.Add(1) == 1 {
				close(started)
				<-release
			}
			return os.ReadFile(path)
		}
		var attempts atomic.Int32
		w.addWatch = func(path string) error {
			if attempts.Add(1) == 1 {
				return os.ErrPermission
			}
			return w.fsw.Add(path)
		}
		w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Create})
		ctx, cancel := donegroup.WithCancel(context.Background())
		t.Cleanup(func() { releaseRead(); cancel(); _ = w.Close(); w.hub.Close(); _ = donegroup.Wait(ctx) })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		if err := w.Start(ctx); err != nil {
			t.Fatal(err)
		}
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("recovery did not start")
		}
		duplicateHandled := make(chan struct{})
		go func() {
			w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Create})
			close(duplicateHandled)
		}()
		select {
		case <-duplicateHandled:
		case <-time.After(2 * time.Second):
			t.Fatal("duplicate create blocked on recovery")
		}
		if err := os.WriteFile(other, []byte("```puml\nBob -> Alice\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		select {
		case event := <-sub:
			want := Event{Name: "changed", Data: map[string]string{"path": other}}
			if !reflect.DeepEqual(event, want) {
				t.Fatalf("event = %+v, want %+v", event, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("normal Markdown update blocked on recovery")
		}
		assertNoTreeEvent(t, sub)
		if got := recoveryReads.Load(); got != 1 {
			t.Fatalf("concurrent recovery reads = %d, want 1", got)
		}
		releaseRead()
		deadline := time.After(3 * time.Second)
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			w.mu.Lock()
			pending := len(w.retries) + len(w.running)
			w.mu.Unlock()
			if pending == 0 {
				break
			}
			select {
			case <-ticker.C:
			case <-deadline:
				t.Fatal("recovery did not finish")
			}
		}
		assertNoTreeEvent(t, sub)
	})
	t.Run("refuses to start after Close", func(t *testing.T) {
		w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()
		if err := w.Start(ctx); !errors.Is(err, fsnotify.ErrClosed) {
			t.Errorf("Start = %v, want %v", err, fsnotify.ErrClosed)
		}
		_ = w.Close()
	})
	t.Run("starting twice is harmless", func(t *testing.T) {
		w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
		ctx, cancel := donegroup.WithCancel(context.Background())
		defer cancel()
		for range 2 {
			if err := w.Start(ctx); err != nil {
				t.Fatalf("Start: %v", err)
			}
		}
		if err := w.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	t.Run("cancels its context when the watch loop ends", func(t *testing.T) {
		w, _, _ := newTestWatcher(t, t.TempDir(), []string{".puml"})
		if err := w.fsw.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-w.ctx.Done():
		case <-time.After(2 * time.Second):
			t.Error("the context is still live after the loop ended")
		}
	})
	t.Run("keeps watching after a watch error", func(t *testing.T) {
		dir := t.TempDir()
		w, hub, _ := newTestWatcher(t, dir, []string{".puml"})
		sub := hub.Subscribe()
		defer hub.Unsubscribe(sub)
		select {
		case w.fsw.Errors <- errors.New("event queue overflowed"):
		case <-time.After(2 * time.Second):
			t.Fatal("the loop did not take the error")
		}
		writeRegistryFile(t, filepath.Join(dir, "a.puml"))
		if _, ok := recv(t, sub, watcherEventWait{name: "tree", timeout: 2 * time.Second}); !ok {
			t.Error("no tree event for a file created after the error")
		}
	})
}

func TestWatcher_Close(t *testing.T) {
	t.Run("stops loop", func(t *testing.T) {
		dir := t.TempDir()
		w, _, _ := newTestWatcher(t, dir, []string{".puml"})
		if err := w.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panic on double close: %v", r)
			}
		}()
		_ = w.Close()
	})
	t.Run("waits for recovery and discards candidates", func(t *testing.T) {
		dir := t.TempDir()
		reg, err := NewRegistry([]string{dir}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		subtree := filepath.Join(dir, "recovering")
		path := filepath.Join(subtree, "diagram.md")
		writeRegistryFile(t, path)
		if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		var attempts atomic.Int32
		w.addWatch = func(path string) error {
			if attempts.Add(1) == 1 {
				return os.ErrPermission
			}
			return w.fsw.Add(path)
		}
		started := make(chan struct{})
		release := make(chan struct{})
		releaseRead := sync.OnceFunc(func() { close(release) })
		reg.readFile = func(path string) ([]byte, error) { close(started); <-release; return os.ReadFile(path) }
		w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Create})
		ctx, cancel := donegroup.WithCancel(context.Background())
		t.Cleanup(func() { releaseRead(); cancel(); _ = w.Close(); w.hub.Close(); _ = donegroup.Wait(ctx) })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		if err := w.Start(ctx); err != nil {
			t.Fatal(err)
		}
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("recovery did not start")
		}
		closed := make(chan error, 1)
		go func() { closed <- w.Close() }()
		select {
		case <-w.ctx.Done():
		case <-time.After(2 * time.Second):
			t.Fatal("Close did not cancel recovery")
		}
		select {
		case err := <-closed:
			t.Fatalf("Close returned before its recovery worker finished: %v", err)
		default:
		}
		releaseRead()
		select {
		case err := <-closed:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Close did not join the recovery worker")
		}
		if reg.Allowed(path) {
			t.Fatal("canceled recovery published candidates")
		}
		w.mu.Lock()
		pending := len(w.retries) + len(w.running)
		w.mu.Unlock()
		if pending != 0 {
			t.Fatal("Close left recovery pending")
		}
		assertNoTreeEvent(t, sub)
	})
	t.Run("cancels the context and drops pending changes", func(t *testing.T) {
		dir := t.TempDir()
		writeRegistryFile(t, filepath.Join(dir, "a.puml"))
		w := newIdleWatcher(t, dir, []string{".puml"})
		w.debounce(fsnotify.Event{Name: filepath.Join(w.registry.sources[0].path, "a.puml"), Op: fsnotify.Write})
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if w.ctx.Err() == nil {
			t.Error("the context is still live")
		}
		if got := pendingPaths(w); len(got) != 0 {
			t.Errorf("pending changes remain: %v", got)
		}
		w.mu.Lock()
		closed := w.closed
		w.mu.Unlock()
		if !closed {
			t.Error("the watcher does not count as closed")
		}
	})
	t.Run("waits for a registration in flight", func(t *testing.T) {
		dir := t.TempDir()
		w := newIdleWatcher(t, dir, []string{".puml"})
		added := filepath.Join(w.registry.sources[0].path, "added")
		writeRegistryFile(t, filepath.Join(added, "a.puml"))
		entered, release := make(chan struct{}, 8), make(chan struct{})
		w.addWatch = func(string) error { entered <- struct{}{}; <-release; return nil }
		go func() { _, _ = w.registerPath(added) }()
		<-entered
		closed := make(chan struct{})
		go func() {
			defer close(closed)
			_ = w.Close()
		}()
		select {
		case <-closed:
			t.Error("Close returned while the registration was still running")
		case <-time.After(200 * time.Millisecond):
		}
		close(release)
		select {
		case <-closed:
		case <-time.After(2 * time.Second):
			t.Error("Close did not return after the registration finished")
		}
	})
}

func TestWatcher_handleEvent(t *testing.T) {
	t.Run("debounces Markdown updates", func(t *testing.T) {
		const diagram = "```puml\nAlice -> Bob\n```"
		for _, tt := range []struct {
			name, before, after string
			getEvents           func(string) []Event
			wantAllowed         bool
		}{
			{"edit title", diagram, "```puml\ntitle Changed\nAlice -> Bob\n```", func(path string) []Event {
				return []Event{{Name: "tree", Data: map[string]any{}}, {Name: "changed", Data: map[string]string{"path": path}}}
			}, true},
			{"edit diagram", diagram, "```puml\nBob -> Alice\n```", func(path string) []Event { return []Event{{Name: "changed", Data: map[string]string{"path": path}}} }, true},
			{"add diagram", "# Notes", diagram, func(path string) []Event {
				return []Event{{Name: "tree", Data: map[string]any{}}, {Name: "changed", Data: map[string]string{"path": path}}}
			}, true},
			{"remove diagram", diagram, "# Notes", func(string) []Event { return []Event{{Name: "tree", Data: map[string]any{}}} }, false},
			{"edit notes", "# Notes", "# More notes", func(string) []Event { return nil }, false},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, "changed.md")
				other := filepath.Join(dir, "other.md")
				hidden := filepath.Join(dir, "hidden.md")
				for name, body := range map[string]string{path: tt.before, other: diagram, hidden: "# Notes"} {
					if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				reg, err := NewRegistry([]string{dir}, []string{".md"})
				if err != nil {
					t.Fatal(err)
				}
				beforeOther := reg.files[other]
				var mu sync.Mutex
				var reads []string
				readCalls := make(chan struct{}, 100)
				reg.readFile = func(name string) ([]byte, error) {
					mu.Lock()
					reads = append(reads, name)
					mu.Unlock()
					readCalls <- struct{}{}
					return os.ReadFile(name)
				}
				hub := NewHub()
				w, err := NewWatcher(reg, hub)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = w.Close(); hub.Close() })
				sub := hub.Subscribe()
				defer hub.Unsubscribe(sub)
				if err := os.WriteFile(path, []byte(tt.after), 0o600); err != nil {
					t.Fatal(err)
				}

				for range 10 {
					w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Write})
				}
				select {
				case <-readCalls:
				case <-time.After(2 * time.Second):
					t.Fatal("write was not processed")
				}
				for _, want := range tt.getEvents(path) {
					select {
					case ev := <-sub:
						if !reflect.DeepEqual(ev, want) {
							t.Fatalf("event = %+v, want %+v", ev, want)
						}
					case <-time.After(2 * time.Second):
						t.Fatalf("missing %s event", want.Name)
					}
				}
				select {
				case ev := <-sub:
					t.Fatalf("unexpected extra event: %+v", ev)
				case <-time.After(3 * debounceInterval):
				}
				mu.Lock()
				defer mu.Unlock()
				if len(reads) != 1 || reads[0] != path {
					t.Fatalf("reads = %v, want only changed file once", reads)
				}
				if reg.Allowed(path) != tt.wantAllowed {
					t.Fatalf("Allowed = %v, want %v", reg.Allowed(path), tt.wantAllowed)
				}
				reg.filesMu.RLock()
				defer reg.filesMu.RUnlock()
				if !reflect.DeepEqual(reg.files[other], beforeOther) {
					t.Fatal("other diagram entry changed")
				}
				if _, ok := reg.files[hidden]; ok {
					t.Fatal("unrelated notes appeared in tree")
				}
			})
		}
	})
	t.Run("Markdown creates use shared discovery rules", func(t *testing.T) {
		const diagram = "```puml\nAlice -> Bob\n```"
		for _, tt := range []struct {
			name         string
			addDirectory bool
		}{
			{"single file creation", false},
			{"directory creation", true},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				existing := filepath.Join(dir, "existing.md")
				if err := os.WriteFile(existing, []byte(diagram), 0o600); err != nil {
					t.Fatal(err)
				}
				reg, err := NewRegistry([]string{dir}, []string{".md"})
				if err != nil {
					t.Fatal(err)
				}
				reads := map[string]int{}
				reg.readFile = func(path string) ([]byte, error) { reads[path]++; return os.ReadFile(path) }
				w, err := NewWatcher(reg, NewHub())
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
				subtree := filepath.Join(dir, "added")
				nested := filepath.Join(subtree, "nested")
				if err := os.MkdirAll(nested, 0o700); err != nil {
					t.Fatal(err)
				}
				visible := filepath.Join(nested, "diagram.MD")
				hidden := filepath.Join(nested, "notes.md")
				for path, body := range map[string]string{visible: diagram, hidden: "# Notes"} {
					if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				if tt.addDirectory {
					w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Create})
				} else {
					w.handleEvent(fsnotify.Event{Name: visible, Op: fsnotify.Create})
					w.handleEvent(fsnotify.Event{Name: hidden, Op: fsnotify.Create})
				}
				if !reg.Allowed(existing) || !reg.Allowed(visible) || reg.Allowed(hidden) {
					t.Fatalf("unexpected Markdown entries: %v", reg.List())
				}
				if reads[existing] != 0 || reads[visible] != 1 || reads[hidden] != 1 {
					t.Fatalf("unexpected read counts: %v", reads)
				}
				if tt.addDirectory {
					watched := map[string]bool{}
					for _, path := range w.fsw.WatchList() {
						watched[path] = true
					}
					if !watched[subtree] || !watched[nested] {
						t.Fatal("missing directory watches")
					}
				}
			})
		}
	})
	t.Run("file create does not rescan sources", func(t *testing.T) {
		dir := t.TempDir()
		w, sub := newTestWatcherForFileEvent(t, dir)
		target := filepath.Join(dir, "target.puml")
		writeRegistryFile(t, target)

		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Create})

		if !w.registry.Allowed(target) {
			t.Fatal("created file was not registered")
		}
		assertWatcherDidNotRescanSources(t, watcherRescanCheck{watcher: w, subscriber: sub, sourceDir: dir})
		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Create})
		assertNoTreeEvent(t, sub)
	})
	t.Run("file remove does not rescan sources", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target.puml")
		writeRegistryFile(t, target)
		w, sub := newTestWatcherForFileEvent(t, dir)
		if err := os.Remove(target); err != nil {
			t.Fatal(err)
		}

		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Remove})

		if w.registry.Allowed(target) {
			t.Fatal("removed file is still registered")
		}
		assertWatcherDidNotRescanSources(t, watcherRescanCheck{watcher: w, subscriber: sub, sourceDir: dir})
		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Remove})
		assertNoTreeEvent(t, sub)
	})
	t.Run("file rename does not rescan sources", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target.puml")
		writeRegistryFile(t, target)
		w, sub := newTestWatcherForFileEvent(t, dir)
		if err := os.Rename(target, target+".renamed"); err != nil {
			t.Fatal(err)
		}

		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Rename})

		if w.registry.Allowed(target) {
			t.Fatal("renamed file is still registered at its old path")
		}
		assertWatcherDidNotRescanSources(t, watcherRescanCheck{watcher: w, subscriber: sub, sourceDir: dir})
		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Rename})
		assertNoTreeEvent(t, sub)
	})
	t.Run("moved in directory registers descendants", func(t *testing.T) {
		dir := t.TempDir()
		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		w, err := NewWatcher(r, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = w.Close()
			w.hub.Close()
		})
		subtree := filepath.Join(dir, "added")
		deep := filepath.Join(subtree, "nested", "diagram.puml")
		writeRegistryFile(t, deep)
		writeRegistryFile(t, filepath.Join(subtree, "notes.txt"))
		sibling := filepath.Join(dir, "added-other", "keep.puml")
		writeRegistryFile(t, sibling)
		if _, err := r.addPath(sibling, nil); err != nil {
			t.Fatal(err)
		}
		w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Create})
		if !r.Allowed(deep) || len(r.List()) != 2 {
			t.Fatalf("unexpected files: %v", r.List())
		}
		watched := map[string]bool{}
		for _, path := range w.fsw.WatchList() {
			watched[path] = true
		}
		if !watched[subtree] || !watched[filepath.Dir(deep)] {
			t.Fatal("missing recursive watches")
		}
		w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Rename})
		if r.Allowed(deep) || !r.Allowed(sibling) {
			t.Fatal("subtree removal crossed path boundary")
		}
	})
	t.Run("existing file create does not emit tree", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target.puml")
		writeRegistryFile(t, target)
		w, sub := newTestWatcherForFileEvent(t, dir)

		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Create})
		assertNoTreeEvent(t, sub)

		if _, ok := recv(t, sub, watcherEventWait{name: "changed", timeout: 2 * time.Second}); !ok {
			t.Fatal("expected changed notification for existing file")
		}
		assertNoTreeEvent(t, sub)
	})
	t.Run("unmatched file events do not emit tree", func(t *testing.T) {
		dir := t.TempDir()
		w, sub := newTestWatcherForFileEvent(t, dir)
		target := filepath.Join(dir, "notes.txt")
		writeRegistryFile(t, target)
		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Create})
		assertNoTreeEvent(t, sub)

		if err := os.Remove(target); err != nil {
			t.Fatal(err)
		}
		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Remove})
		assertNoTreeEvent(t, sub)
		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Rename})
		assertNoTreeEvent(t, sub)
	})
	t.Run("single file source ignores sibling events", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target.puml")
		writeRegistryFile(t, target)
		r, err := NewRegistry([]string{target}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		w, err := NewWatcher(r, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		sub := w.hub.Subscribe()
		t.Cleanup(func() {
			_ = w.Close()
			w.hub.Unsubscribe(sub)
			w.hub.Close()
		})
		sibling := filepath.Join(dir, "other.puml")
		writeRegistryFile(t, sibling)
		for _, op := range []fsnotify.Op{fsnotify.Create, fsnotify.Remove, fsnotify.Rename} {
			w.handleEvent(fsnotify.Event{Name: sibling, Op: op})
			assertNoTreeEvent(t, sub)
		}
	})
	t.Run("empty directory watches without tree notification", func(t *testing.T) {
		dir := t.TempDir()
		w, sub := newTestWatcherForFileEvent(t, dir)
		subtree := filepath.Join(dir, "empty")
		if err := os.Mkdir(subtree, 0o700); err != nil {
			t.Fatal(err)
		}
		w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Create})
		assertNoTreeEvent(t, sub)
		watched := false
		for _, path := range w.fsw.WatchList() {
			if path == subtree {
				watched = true
			}
		}
		if !watched {
			t.Fatal("empty directory was not watched")
		}
		target := filepath.Join(subtree, "new.puml")
		writeRegistryFile(t, target)
		w.handleEvent(fsnotify.Event{Name: target, Op: fsnotify.Create})
		if !w.registry.Allowed(target) {
			t.Fatal("file in new directory was not registered")
		}
		assertWatcherDidNotRescanSources(t, watcherRescanCheck{watcher: w, subscriber: sub, sourceDir: dir})
	})
	t.Run("Markdown without diagram does not emit tree", func(t *testing.T) {
		dir := t.TempDir()
		reg, err := NewRegistry([]string{dir}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		path := filepath.Join(dir, "notes.md")
		if err := os.WriteFile(path, []byte("# Notes"), 0o600); err != nil {
			t.Fatal(err)
		}
		w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Create})
		assertNoTreeEvent(t, sub)
		if reg.Allowed(path) {
			t.Fatal("Markdown without a diagram was registered")
		}
	})
	t.Run("logs directory watch failure", func(t *testing.T) {
		dir := t.TempDir()
		reg, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
		if err := w.fsw.Close(); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "added")
		writeRegistryFile(t, filepath.Join(path, "diagram.puml"))
		var output bytes.Buffer
		previous := log.Writer()
		log.SetOutput(&output)
		t.Cleanup(func() { log.SetOutput(previous) })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Create})
		if got := output.String(); !strings.Contains(got, strconv.Quote(path)) || !strings.Contains(got, fsnotify.ErrClosed.Error()) {
			t.Fatalf("watch failure missing path or cause: %q", got)
		}
		if len(reg.List()) != 0 {
			t.Fatal("failed directory registration changed Registry")
		}
		assertNoTreeEvent(t, sub)
	})
	t.Run("does not hold mutex during Markdown read", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "diagram.md")
		if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		reg, err := NewRegistry([]string{dir}, []string{".md", ".puml"})
		if err != nil {
			t.Fatal(err)
		}
		started := make(chan struct{})
		release := make(chan struct{})
		releaseRead := sync.OnceFunc(func() { close(release) })
		defer releaseRead()
		reg.readFile = func(path string) ([]byte, error) {
			close(started)
			<-release
			return os.ReadFile(path)
		}
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Write})
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("Markdown read did not start")
		}
		scheduled := make(chan struct{})
		go func() {
			w.handleEvent(fsnotify.Event{Name: filepath.Join(dir, "other.puml"), Op: fsnotify.Write})
			close(scheduled)
		}()
		select {
		case <-scheduled:
		case <-time.After(2 * time.Second):
			t.Fatal("another file's event blocked on Markdown I/O")
		}
		closed := make(chan error, 1)
		go func() { closed <- w.Close() }()
		select {
		case err := <-closed:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Close blocked on Markdown I/O")
		}
		releaseRead()
		if _, ok := recv(t, sub, watcherEventWait{name: "changed", timeout: 2 * time.Second}); !ok {
			t.Fatal("in-flight update did not finish after the read was released")
		}
	})
	t.Run("read failure preserves Markdown until next write", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "diagram.md")
		if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		reg, err := NewRegistry([]string{path}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		before := reg.List()
		read := make(chan struct{}, 1)
		reg.readFile = func(string) ([]byte, error) { read <- struct{}{}; return nil, os.ErrPermission }
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Write})
		select {
		case <-read:
		case <-time.After(2 * time.Second):
			t.Fatal("write was not processed")
		}
		select {
		case event := <-sub:
			t.Fatalf("read failure emitted an event: %+v", event)
		case <-time.After(2 * debounceInterval):
		}
		if !reflect.DeepEqual(reg.List(), before) {
			t.Fatal("read failure changed the file tree")
		}
		reg.updateSerialMu.Lock()
		reg.readFile = os.ReadFile
		reg.updateSerialMu.Unlock()
		if err := os.WriteFile(path, []byte("```puml\nBob -> Alice\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Write})
		select {
		case event := <-sub:
			want := Event{Name: "changed", Data: map[string]string{"path": path}}
			if !reflect.DeepEqual(event, want) {
				t.Fatalf("retry event = %+v, want %+v", event, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("next successful write did not update the preview")
		}
	})
	t.Run("debounces only what may have changed a diagram", func(t *testing.T) {
		for _, tt := range []struct {
			name string
			file string
			op   fsnotify.Op
			want bool
		}{
			{"write of a diagram", "a.puml", fsnotify.Write, true},
			{"rename of a diagram", "a.puml", fsnotify.Rename, true},
			{"removal of a diagram", "a.puml", fsnotify.Remove, false},
			{"write of another file", "x.txt", fsnotify.Write, false},
			{"removal of another file", "x.txt", fsnotify.Remove, false},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				writeRegistryFile(t, filepath.Join(dir, "a.puml"))
				writeRegistryFile(t, filepath.Join(dir, "x.txt"))
				w := newIdleWatcher(t, dir, []string{".puml"})
				w.handleEvent(fsnotify.Event{Name: filepath.Join(w.registry.sources[0].path, tt.file), Op: tt.op})
				if got := len(pendingPaths(w)) == 1; got != tt.want {
					t.Errorf("debounced = %v, want %v", got, tt.want)
				}
			})
		}
	})
	t.Run("does not debounce a directory that could not be watched", func(t *testing.T) {
		captureLog(t)
		dir := t.TempDir()
		w := newIdleWatcher(t, dir, []string{".puml"})
		added := filepath.Join(w.registry.sources[0].path, "added")
		writeRegistryFile(t, filepath.Join(added, "a.puml"))
		w.addWatch = func(string) error { return os.ErrPermission }
		w.handleEvent(fsnotify.Event{Name: added, Op: fsnotify.Create})
		if got := pendingPaths(w); len(got) != 0 {
			t.Errorf("debounced %v", got)
		}
	})
	t.Run("removal keeps the retries of unrelated paths", func(t *testing.T) {
		w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
		root := w.registry.sources[0].path
		w.retries[filepath.Join(root, "gone", "sub")] = watchRetry{delay: time.Second}
		w.retries[filepath.Join(root, "kept")] = watchRetry{delay: time.Minute}
		w.handleEvent(fsnotify.Event{Name: filepath.Join(root, "gone"), Op: fsnotify.Remove})
		want := map[string]time.Duration{filepath.Join(root, "kept"): time.Minute}
		if got := retryDelays(w); !reflect.DeepEqual(got, want) {
			t.Errorf("retries = %v, want %v", got, want)
		}
	})
	t.Run("emits tree when a listed diagram is replaced", func(t *testing.T) {
		for _, tt := range []struct {
			name     string
			replaced bool
		}{
			{"by a new file", true},
			{"by nothing", false},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				writeRegistryFile(t, filepath.Join(dir, "a.puml"))
				w := newIdleWatcher(t, dir, []string{".puml"})
				path := filepath.Join(w.registry.sources[0].path, "a.puml")
				if !tt.replaced {
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				}
				sub := w.hub.Subscribe()
				defer w.hub.Unsubscribe(sub)
				w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Remove | fsnotify.Create})
				if got := nextEvent(t, sub); got != "tree" {
					t.Errorf("first event = %q, want tree", got)
				}
				if got := len(w.registry.List()) == 1; got != tt.replaced {
					t.Errorf("listed = %v, want %v", got, tt.replaced)
				}
			})
		}
	})
}

func newTestWatcherForFileEvent(t *testing.T, dir string) (*Watcher, chan Event) {
	t.Helper()
	writeRegistryFile(t, filepath.Join(dir, "existing", "keep.puml"))
	reg, err := NewRegistry([]string{dir}, []string{".puml"})
	if err != nil {
		t.Fatal(err)
	}
	w, err := NewWatcher(reg, NewHub())
	if err != nil {
		t.Fatal(err)
	}
	sub := w.hub.Subscribe()
	t.Cleanup(func() {
		_ = w.Close()
		w.hub.Unsubscribe(sub)
		w.hub.Close()
	})
	writeRegistryFile(t, filepath.Join(dir, "unreported.puml"))
	return w, sub
}

type watcherRescanCheck struct {
	watcher    *Watcher
	subscriber chan Event
	sourceDir  string
}

func assertWatcherDidNotRescanSources(t *testing.T, check watcherRescanCheck) {
	t.Helper()
	w, sub, dir := check.watcher, check.subscriber, check.sourceDir
	if w.registry.Allowed(filepath.Join(dir, "unreported.puml")) {
		t.Error("event rescanned unrelated files")
	}
	if !w.registry.Allowed(filepath.Join(dir, "existing", "keep.puml")) {
		t.Error("unrelated registered file was removed")
	}
	select {
	case ev := <-sub:
		if ev.Name != "tree" {
			t.Errorf("expected tree, got %s", ev.Name)
		}
	default:
		t.Error("missing tree notification")
	}
}

func assertNoTreeEvent(t *testing.T, sub chan Event) {
	t.Helper()
	for {
		select {
		case ev, ok := <-sub:
			if !ok {
				return
			}
			if ev.Name == "tree" {
				t.Fatal("unexpected tree notification without a Registry change")
			}
		default:
			return
		}
	}
}

func TestWatcher_retryPaths(t *testing.T) {
	t.Run("recovery backoff is capped and close cancels it", func(t *testing.T) {
		dir := t.TempDir()
		reg, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
		path := filepath.Join(dir, "added")
		writeRegistryFile(t, filepath.Join(path, "diagram.puml"))
		attempts := 0
		w.addWatch = func(string) error { attempts++; return os.ErrPermission }
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Create})
		for _, want := range []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond, 1600 * time.Millisecond, 3200 * time.Millisecond, 5 * time.Second, 5 * time.Second} {
			if got := w.retries[path].delay; got != want {
				t.Fatalf("retry delay = %s, want %s", got, want)
			}
			before := attempts
			w.retryPaths(time.Time{})
			if attempts != before {
				t.Fatal("retry ran before its deadline")
			}
			w.retryPaths(time.Now().Add(time.Hour))
		}
		if len(reg.List()) != 0 {
			t.Fatal("repeated failures changed the Registry")
		}
		assertNoTreeEvent(t, sub)
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		before := attempts
		w.retryPaths(time.Now().Add(time.Hour))
		if attempts != before || len(w.retries) != 0 {
			t.Fatal("Close did not cancel recovery")
		}
	})
	t.Run("removal cancels directory recovery", func(t *testing.T) {
		for _, tt := range []struct {
			name  string
			input fsnotify.Op
			want  int
		}{
			{"remove", fsnotify.Remove, 0},
			{"rename", fsnotify.Rename, 0},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				reg, err := NewRegistry([]string{dir}, []string{".puml"})
				if err != nil {
					t.Fatal(err)
				}
				w, err := NewWatcher(reg, NewHub())
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
				path := filepath.Join(dir, "added")
				writeRegistryFile(t, filepath.Join(path, "diagram.puml"))
				attempts := 0
				w.addWatch = func(string) error { attempts++; return os.ErrPermission }
				w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Create})
				w.handleEvent(fsnotify.Event{Name: path, Op: tt.input})
				before := attempts
				w.retryPaths(time.Now().Add(time.Hour))
				if len(w.retries) != tt.want || attempts != before {
					t.Fatal("removed subtree was retried")
				}
			})
		}
	})
	t.Run("watch recovery without registry change does not emit tree", func(t *testing.T) {
		dir := t.TempDir()
		subtree := filepath.Join(dir, "existing")
		writeRegistryFile(t, filepath.Join(subtree, "diagram.puml"))
		reg, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		before := reg.List()
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		w.addWatch = func(string) error { return os.ErrPermission }
		w.handleEvent(fsnotify.Event{Name: subtree, Op: fsnotify.Create})
		assertNoTreeEvent(t, sub)
		w.addWatch = w.fsw.Add
		w.retryPaths(time.Now().Add(time.Hour))
		if len(w.retries) != 0 {
			t.Fatal("successful recovery stayed pending")
		}
		if !reflect.DeepEqual(reg.List(), before) {
			t.Fatal("watch recovery changed existing entries")
		}
		assertNoTreeEvent(t, sub)
	})
	t.Run("file read recovery updates preview without tree", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "diagram.md")
		if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		reg, err := NewRegistry([]string{path}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		reg.readFile = func(string) ([]byte, error) { return nil, os.ErrPermission }
		w, err := NewWatcher(reg, NewHub())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = w.Close(); w.hub.Close() })
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		w.handleEvent(fsnotify.Event{Name: path, Op: fsnotify.Create})
		select {
		case event := <-sub:
			t.Fatalf("failed creation emitted an event: %+v", event)
		case <-time.After(2 * debounceInterval):
		}
		w.retryPaths(time.Now().Add(time.Hour))
		select {
		case event := <-sub:
			t.Fatalf("failed retry emitted an event: %+v", event)
		default:
		}
		reg.readFile = os.ReadFile
		w.retryPaths(time.Now().Add(time.Hour))
		select {
		case event := <-sub:
			want := Event{Name: "changed", Data: map[string]string{"path": path}}
			if !reflect.DeepEqual(event, want) {
				t.Fatalf("recovery event = %+v, want %+v", event, want)
			}
		default:
			t.Fatal("successful read recovery did not update the preview")
		}
		assertNoTreeEvent(t, sub)
	})
	t.Run("retries every due path", func(t *testing.T) {
		captureLog(t)
		w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
		root := w.registry.sources[0].path
		first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
		writeRegistryFile(t, filepath.Join(first, "a.puml"))
		writeRegistryFile(t, filepath.Join(second, "a.puml"))
		w.addWatch = func(string) error { return os.ErrPermission }
		w.retries[first] = watchRetry{delay: 100 * time.Millisecond}
		w.retries[second] = watchRetry{delay: 100 * time.Millisecond}
		w.retryPaths(time.Now())
		want := map[string]time.Duration{first: 200 * time.Millisecond, second: 200 * time.Millisecond}
		if got := retryDelays(w); !reflect.DeepEqual(got, want) {
			t.Errorf("retries = %v, want %v", got, want)
		}
	})
	t.Run("emits only tree for a recovered directory", func(t *testing.T) {
		w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
		added := filepath.Join(w.registry.sources[0].path, "added")
		writeRegistryFile(t, filepath.Join(added, "a.puml"))
		w.retries[added] = watchRetry{delay: 100 * time.Millisecond}
		sub := w.hub.Subscribe()
		w.retryPaths(time.Now())
		w.hub.Unsubscribe(sub)
		var got []string
		for ev := range sub {
			got = append(got, ev.Name)
		}
		if want := []string{"tree"}; !reflect.DeepEqual(got, want) {
			t.Errorf("events = %v, want %v", got, want)
		}
	})
}

func TestWatcher_debounce(t *testing.T) {
	t.Run("waits 100ms for further events", func(t *testing.T) {
		if want := 100 * time.Millisecond; debounceInterval != want {
			t.Errorf("debounceInterval = %v, want %v", debounceInterval, want)
		}
	})
	t.Run("ignores events after Close", func(t *testing.T) {
		dir := t.TempDir()
		writeRegistryFile(t, filepath.Join(dir, "a.puml"))
		w := newIdleWatcher(t, dir, []string{".puml"})
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		w.debounce(fsnotify.Event{Name: filepath.Join(w.registry.sources[0].path, "a.puml"), Op: fsnotify.Write})
		if got := pendingPaths(w); len(got) != 0 {
			t.Errorf("pending changes after Close: %v", got)
		}
	})
	t.Run("rereads Markdown when any event in quick succession was a write", func(t *testing.T) {
		for _, tt := range []struct {
			name   string
			first  fsnotify.Op
			second fsnotify.Op
		}{
			{"write then create", fsnotify.Write, fsnotify.Create},
			{"create then write", fsnotify.Create, fsnotify.Write},
		} {
			t.Run(tt.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "diagram.md")
				if err := os.WriteFile(path, []byte("```puml\ntitle Before\nAlice -> Bob\n```\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				w := newIdleWatcher(t, path, []string{".md"})
				path = w.registry.List()[0].Path
				if err := os.WriteFile(path, []byte("```puml\ntitle After\nAlice -> Bob\n```\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				sub := w.hub.Subscribe()
				defer w.hub.Unsubscribe(sub)
				w.debounce(fsnotify.Event{Name: path, Op: tt.first})
				w.debounce(fsnotify.Event{Name: path, Op: tt.second})
				if first, second := nextEvent(t, sub), nextEvent(t, sub); first != "tree" || second != "changed" {
					t.Errorf("events = %q, %q; want tree, changed", first, second)
				}
				if got := w.registry.List()[0].Diagrams[0].Title; got != "After" {
					t.Errorf("title = %q, want After", got)
				}
				if got := pendingPaths(w); len(got) != 0 {
					t.Errorf("pending changes remain: %v", got)
				}
			})
		}
	})
	t.Run("a create alone does not reread Markdown", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "diagram.md")
		if err := os.WriteFile(path, []byte("```puml\ntitle Before\nAlice -> Bob\n```\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		w := newIdleWatcher(t, path, []string{".md"})
		path = w.registry.List()[0].Path
		if err := os.WriteFile(path, []byte("```puml\ntitle After\nAlice -> Bob\n```\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		w.debounce(fsnotify.Event{Name: path, Op: fsnotify.Create})
		if got := nextEvent(t, sub); got != "changed" {
			t.Errorf("first event = %q, want changed", got)
		}
		if got := w.registry.List()[0].Diagrams[0].Title; got != "Before" {
			t.Errorf("title = %q, want Before", got)
		}
	})
	t.Run("a write of a PlantUML file leaves the Registry alone", func(t *testing.T) {
		dir := t.TempDir()
		writeRegistryFile(t, filepath.Join(dir, "a.puml"))
		w := newIdleWatcher(t, dir, []string{".puml"})
		w.registry.filesMu.Lock()
		before := w.registry.revision
		w.registry.filesMu.Unlock()
		sub := w.hub.Subscribe()
		defer w.hub.Unsubscribe(sub)
		w.debounce(fsnotify.Event{Name: w.registry.List()[0].Path, Op: fsnotify.Write})
		if got := nextEvent(t, sub); got != "changed" {
			t.Errorf("first event = %q, want changed", got)
		}
		w.registry.filesMu.Lock()
		after := w.registry.revision
		w.registry.filesMu.Unlock()
		if after != before {
			t.Errorf("revision went from %d to %d", before, after)
		}
	})
	t.Run("logs a Markdown file that cannot be read", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "diagram.md")
		if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob\n```\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		w := newIdleWatcher(t, path, []string{".md"})
		path = w.registry.List()[0].Path
		w.registry.readFile = func(string) ([]byte, error) { return nil, os.ErrPermission }
		var logged syncBuffer
		out, flags := log.Writer(), log.Flags()
		log.SetOutput(&logged)
		log.SetFlags(0)
		t.Cleanup(func() { log.SetOutput(out); log.SetFlags(flags) })
		w.debounce(fsnotify.Event{Name: path, Op: fsnotify.Write})
		for range 200 {
			if logged.String() != "" {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		want := "failed to update watched path " + strconv.Quote(path) + ": "
		if got := logged.String(); !strings.HasPrefix(got, want) || !strings.HasSuffix(got, os.ErrPermission.Error()+"\n") {
			t.Errorf("logged %q, want %q and the cause", got, want)
		}
	})
}

func TestWatcher_registerPath(t *testing.T) {
	for _, tt := range []struct {
		name string
		got  time.Duration
		want time.Duration
	}{
		{"retries after 100ms at first", watchRetryInterval, 100 * time.Millisecond},
		{"retries after 5s at most", maxWatchRetryInterval, 5 * time.Second},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("interval = %v, want %v", tt.got, tt.want)
			}
		})
	}
	t.Run("reports a registration already in progress", func(t *testing.T) {
		w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
		path := filepath.Join(w.registry.sources[0].path, "added")
		w.mu.Lock()
		w.running[path] = true
		w.mu.Unlock()
		changed, err := w.registerPath(path)
		if changed || !errors.Is(err, errWatchRegistrationInProgress) {
			t.Errorf("registerPath = %v, %v; want false, %v", changed, err, errWatchRegistrationInProgress)
		}
		if want := "watch registration already in progress"; errWatchRegistrationInProgress.Error() != want {
			t.Errorf("error text = %q, want %q", errWatchRegistrationInProgress, want)
		}
	})
	t.Run("refuses after Close without leaving work behind", func(t *testing.T) {
		w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		changed, err := w.registerPath(w.registry.sources[0].path)
		if changed || !errors.Is(err, fsnotify.ErrClosed) {
			t.Errorf("registerPath = %v, %v; want false, %v", changed, err, fsnotify.ErrClosed)
		}
		w.mu.Lock()
		running := len(w.running)
		w.mu.Unlock()
		if running != 0 {
			t.Errorf("%d registrations count as running", running)
		}
		_ = w.Close()
	})
	t.Run("schedules a retry and logs the failure", func(t *testing.T) {
		logged := captureLog(t)
		w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
		added := filepath.Join(w.registry.sources[0].path, "added")
		writeRegistryFile(t, filepath.Join(added, "a.puml"))
		w.addWatch = func(string) error { return os.ErrPermission }
		changed, err := w.registerPath(added)
		if changed || !errors.Is(err, os.ErrPermission) {
			t.Errorf("registerPath = %v, %v; want false, %v", changed, err, os.ErrPermission)
		}
		if got, want := retryDelays(w), map[string]time.Duration{added: 100 * time.Millisecond}; !reflect.DeepEqual(got, want) {
			t.Errorf("retries = %v, want %v", got, want)
		}
		want := "failed to register watched path " + strconv.Quote(added) + ": "
		if got := logged.String(); !strings.HasPrefix(got, want) || !strings.HasSuffix(got, os.ErrPermission.Error()+"; retry in 100ms\n") {
			t.Errorf("logged %q, want %q, the cause and the delay", got, want)
		}
	})
	t.Run("schedules no retry once the watcher stops", func(t *testing.T) {
		stops := map[string]func(*Watcher){"canceled": func(w *Watcher) { w.cancel() }, "closed": func(w *Watcher) { w.mu.Lock(); w.closed = true; w.mu.Unlock() }}
		for name, stop := range stops {
			t.Run(name, func(t *testing.T) {
				logged := captureLog(t)
				w := newIdleWatcher(t, t.TempDir(), []string{".puml"})
				added := filepath.Join(w.registry.sources[0].path, "added")
				writeRegistryFile(t, filepath.Join(added, "a.puml"))
				w.addWatch = func(string) error { stop(w); return os.ErrPermission }
				changed, err := w.registerPath(added)
				if changed || err == nil {
					t.Errorf("registerPath = %v, %v; want false and an error", changed, err)
				}
				if got := retryDelays(w); len(got) != 0 {
					t.Errorf("retries = %v, want none", got)
				}
				if logged.Len() != 0 {
					t.Errorf("logged %q", logged.String())
				}
			})
		}
	})
}
