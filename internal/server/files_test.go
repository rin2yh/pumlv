package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNewRegistry(t *testing.T) {
	t.Run("discovers files and rejects others", func(t *testing.T) {
		dir := t.TempDir()
		puml := filepath.Join(dir, "seq.puml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		other := filepath.Join(dir, "notes.txt")
		if err := os.WriteFile(other, []byte("hi"), 0o600); err != nil {
			t.Fatal(err)
		}

		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatalf("NewRegistry: %v", err)
		}
		files := r.List()
		if len(files) != 1 {
			t.Fatalf("expected 1 file, got %d (%v)", len(files), files)
		}
		if files[0].Name != "seq.puml" {
			t.Errorf("unexpected file name: %q", files[0].Name)
		}
		if !r.Allowed(puml) {
			t.Error("expected the .puml file to be allowed")
		}
		if r.Allowed(other) {
			t.Error("expected the .txt file to be rejected")
		}
	})
	t.Run("handles a single file", func(t *testing.T) {
		dir := t.TempDir()
		puml := filepath.Join(dir, "diagram.plantuml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		r, err := NewRegistry([]string{puml}, []string{".puml", ".plantuml"})
		if err != nil {
			t.Fatalf("NewRegistry: %v", err)
		}
		files := r.List()
		if len(files) != 1 {
			t.Fatalf("expected 1 file, got %d", len(files))
		}
		if !r.Allowed(puml) {
			t.Error("expected the single file to be allowed")
		}
	})

	t.Run("normalizes extensions", func(t *testing.T) {
		dir := t.TempDir()
		for _, name := range []string{"a.puml", "b.PUML", "c.wsd", "trailing.", "plain"} {
			writeRegistryFile(t, filepath.Join(dir, name))
		}
		r, err := NewRegistry([]string{dir}, []string{"", "puml", ".WSD"})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range r.List() {
			got = append(got, f.Name)
		}
		if want := []string{"a.puml", "b.PUML", "c.wsd"}; !reflect.DeepEqual(got, want) {
			t.Errorf("listed %v, want %v", got, want)
		}
	})

	t.Run("fails without a working directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "gone")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		if err := os.Remove(dir); err != nil {
			t.Skip(err)
		}
		if _, err := os.Getwd(); err == nil {
			t.Skip("the working directory is known although it was removed")
		}
		if r, err := NewRegistry([]string{"."}, []string{".puml"}); err == nil {
			t.Errorf("NewRegistry = %v, nil; want an error", r)
		}
	})
}

func TestRegistry_Refresh(t *testing.T) {
	t.Run("picks up new files", func(t *testing.T) {
		dir := t.TempDir()
		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatalf("NewRegistry: %v", err)
		}
		if got := len(r.List()); got != 0 {
			t.Fatalf("expected empty, got %d", got)
		}
		puml := filepath.Join(dir, "new.puml")
		if err := os.WriteFile(puml, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := r.Refresh(); err != nil {
			t.Fatalf("Refresh: %v", err)
		}
		if got := len(r.List()); got != 1 {
			t.Fatalf("expected 1, got %d", got)
		}
	})
	t.Run("refreshes Markdown visibility", func(t *testing.T) {
		for _, tt := range []struct {
			name  string
			input string
		}{
			{"directory input", "."},
			{"single file input", "diagram.MD"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, "diagram.MD")
				if err := os.WriteFile(path, []byte("# Notes"), 0o600); err != nil {
					t.Fatal(err)
				}
				reg, err := NewRegistry([]string{filepath.Join(dir, tt.input)}, []string{".md"})
				if err != nil {
					t.Fatal(err)
				}
				if len(reg.List()) != 0 {
					t.Fatal("Markdown without a block is visible")
				}
				for _, step := range []struct {
					source      string
					wantAllowed bool
				}{
					{"# Diagram\n```puml\nAlice -> Bob\n```\nprose", true},
					{"# Notes again", false},
				} {
					if err := os.WriteFile(path, []byte(step.source), 0o600); err != nil {
						t.Fatal(err)
					}
					if err := reg.Refresh(); err != nil {
						t.Fatal(err)
					}
					if got := reg.Allowed(path); got != step.wantAllowed {
						t.Fatalf("Allowed = %v, want %v", got, step.wantAllowed)
					}
				}
			})
		}
	})
	t.Run("read failure skips the unreadable file", func(t *testing.T) {
		for _, tt := range []struct {
			name   string
			inputs []string
			want   error
		}{
			{"directory source", []string{"."}, os.ErrPermission},
			{"single file sources", []string{"diagram.md", "a-new.md"}, os.ErrPermission},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, "diagram.md")
				added := filepath.Join(dir, "a-new.md")
				for file, source := range map[string]string{
					path:  "```puml\nAlice -> Bob\n```",
					added: "```puml\nBob -> Alice\n```",
				} {
					if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				var inputs []string
				for _, input := range tt.inputs {
					inputs = append(inputs, filepath.Join(dir, input))
				}
				reg, err := NewRegistry(inputs, []string{".md"})
				if err != nil {
					t.Fatal(err)
				}
				reg.readFile = func(name string) ([]byte, error) {
					if name == path {
						return nil, tt.want
					}
					return os.ReadFile(name)
				}
				if err := reg.Refresh(); err != nil {
					t.Fatalf("Refresh: %v", err)
				}
				if reg.Allowed(path) {
					t.Fatal("unreadable file was registered")
				}
				if !reg.Allowed(added) {
					t.Fatal("refresh did not continue with readable file")
				}
				reg.readFile = os.ReadFile
				if err := reg.Refresh(); err != nil {
					t.Fatal(err)
				}
				if !reg.Allowed(path) || !reg.Allowed(added) {
					t.Fatal("readable files missing after recovery")
				}
			})
		}
	})

	t.Run("skips directories named like diagrams", func(t *testing.T) {
		dir := t.TempDir()
		inner := filepath.Join(dir, "folder.puml", "inner.puml")
		writeRegistryFile(t, inner)
		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		got := r.List()
		if len(got) != 1 || got[0].Path != inner {
			t.Errorf("List() = %v, want only %s", got, inner)
		}
	})

	t.Run("logs what it skips", func(t *testing.T) {
		t.Run("directory that is gone", func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "source")
			kept := filepath.Join(t.TempDir(), "kept.puml")
			writeRegistryFile(t, filepath.Join(dir, "a.puml"))
			writeRegistryFile(t, kept)
			r, err := NewRegistry([]string{dir, kept}, []string{".puml"})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
			logged := captureLog(t)
			if err := r.Refresh(); err != nil {
				t.Fatalf("Refresh: %v", err)
			}
			if got := r.List(); len(got) != 1 || got[0].Path != kept {
				t.Errorf("List() = %v, want only %s", got, kept)
			}
			want := "skip unreadable path " + strconv.Quote(dir) + " during registry refresh: "
			if !strings.HasPrefix(logged.String(), want) || !strings.Contains(logged.String(), "no such file") {
				t.Errorf("logged %q, want %q and the reason", logged, want)
			}
		})

		for _, tt := range []struct {
			name   string
			inputs []string
		}{
			{"file in a directory source", []string{"."}},
			{"file source", []string{"diagram.md"}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, "diagram.md")
				if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob\n```"), 0o600); err != nil {
					t.Fatal(err)
				}
				var inputs []string
				for _, input := range tt.inputs {
					inputs = append(inputs, filepath.Join(dir, input))
				}
				r, err := NewRegistry(inputs, []string{".md"})
				if err != nil {
					t.Fatal(err)
				}
				r.readFile = func(string) ([]byte, error) { return nil, os.ErrPermission }
				logged := captureLog(t)
				if err := r.Refresh(); err != nil {
					t.Fatalf("Refresh: %v", err)
				}
				want := "skip unreadable file " + strconv.Quote(path) + " during registry refresh: read Markdown " +
					strconv.Quote(path) + ": permission denied\n"
				if logged.String() != want {
					t.Errorf("logged %q, want %q", logged, want)
				}
			})
		}
	})
}

func TestRegistry_Update(t *testing.T) {
	t.Run("uses only the changed file", func(t *testing.T) {
		for _, tt := range []struct {
			name                string
			inputs              []string
			wantRel, wantSource string
		}{
			{"directory", []string{"."}, "nested/diagram.md", "."},
			{"single file", []string{"nested/diagram.md", "other.md"}, "diagram.md", "nested"},
			{"overlapping sources", []string{".", "nested/diagram.md"}, "diagram.md", "nested"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				nested := filepath.Join(dir, "nested")
				if err := os.Mkdir(nested, 0o700); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(nested, "diagram.md")
				other := filepath.Join(dir, "other.md")
				for _, file := range []string{path, other} {
					if err := os.WriteFile(file, []byte("# Notes"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				var inputs []string
				for _, input := range tt.inputs {
					inputs = append(inputs, filepath.Join(dir, input))
				}
				reg, err := NewRegistry(inputs, []string{".md"})
				if err != nil {
					t.Fatal(err)
				}
				var reads []string
				reg.readFile = func(name string) ([]byte, error) {
					reads = append(reads, name)
					return os.ReadFile(name)
				}
				for _, step := range []struct {
					source           string
					changed, allowed bool
				}{
					{"```puml\nAlice -> Bob\n```", true, true},
					{"```puml\nBob -> Alice\n```", false, true},
					{"# Notes", true, false},
					{"# Still notes", false, false},
				} {
					if err := os.WriteFile(path, []byte(step.source), 0o600); err != nil {
						t.Fatal(err)
					}
					reads = nil
					if changed, err := reg.Update(path); err != nil || changed != step.changed {
						t.Fatalf("Update = %v, %v; want %v, nil", changed, err, step.changed)
					}
					if reg.Allowed(path) != step.allowed {
						t.Fatalf("Allowed = %v, want %v", reg.Allowed(path), step.allowed)
					}
					if len(reads) != 1 || reads[0] != path {
						t.Fatalf("read files %v, want only %s", reads, path)
					}
					if step.allowed {
						want := FileEntry{Path: path, Rel: filepath.FromSlash(tt.wantRel), Name: "diagram.md", Source: filepath.Join(dir, tt.wantSource)}
						want.Diagrams = []MarkdownDiagram{{Line: 1}}
						if got := reg.List(); len(got) != 1 || !reflect.DeepEqual(got[0], want) {
							t.Fatalf("entries = %+v, want %+v", got, want)
						}
					}
				}
			})
		}
	})
	t.Run("rejects unwatched paths", func(t *testing.T) {
		dir := t.TempDir()
		source := filepath.Join(dir, "watched")
		if err := os.Mkdir(source, 0o700); err != nil {
			t.Fatal(err)
		}
		reg, err := NewRegistry([]string{source}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		reg.readFile = func(path string) ([]byte, error) { t.Fatalf("unexpected read: %s", path); return nil, nil }
		for _, path := range []string{filepath.Join(dir, "outside.md"), filepath.Join(dir, "watched-other", "diagram.md"), filepath.Join(source, "notes.txt")} {
			if changed, err := reg.Update(path); err != nil || changed || reg.Allowed(path) {
				t.Fatalf("unwatched path allowed: %s", path)
			}
		}
	})
	t.Run("preserves entries on read error", func(t *testing.T) {
		for _, tt := range []struct {
			name  string
			input error
		}{
			{"permission denied", os.ErrPermission},
			{"temporarily missing", os.ErrNotExist},
		} {
			t.Run(tt.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "diagram.md")
				if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob\n```"), 0o600); err != nil {
					t.Fatal(err)
				}
				reg, err := NewRegistry([]string{path}, []string{".md"})
				if err != nil {
					t.Fatal(err)
				}
				before := reg.List()
				reg.readFile = func(string) ([]byte, error) { return nil, tt.input }
				changed, err := reg.Update(path)
				if changed || !errors.Is(err, tt.input) {
					t.Fatalf("Update = %v, %v; want false, %v", changed, err, tt.input)
				}
				if got := reg.List(); !reflect.DeepEqual(got, before) {
					t.Fatalf("read error changed entries: %v", got)
				}

				reg.readFile = os.ReadFile
				if err := os.WriteFile(path, []byte("# Notes"), 0o600); err != nil {
					t.Fatal(err)
				}
				if changed, err := reg.Update(path); err != nil || !changed {
					t.Fatalf("retry = %v, %v; want true, nil", changed, err)
				}
				if reg.Allowed(path) {
					t.Fatal("readable Markdown without a diagram stayed registered")
				}
			})
		}
	})
}

func writeRegistryFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("@startuml\n@enduml\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRegistry_addPath(t *testing.T) {
	t.Run("incremental source rules", func(t *testing.T) {
		tests := []struct {
			name             string
			input            string
			wantOtherAllowed bool
		}{
			{name: "directory source", input: ".", wantOtherAllowed: true},
			{name: "single file source", input: "diagram.PUML", wantOtherAllowed: false},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				file := filepath.Join(dir, "diagram.PUML")
				writeRegistryFile(t, file)
				source := filepath.Join(dir, tt.input)
				r, err := NewRegistry([]string{source}, []string{"puml"})
				if err != nil {
					t.Fatal(err)
				}
				want := r.List()
				if !r.removePath(file) {
					t.Fatal("removing a registered file reported no change")
				}
				if r.removePath(file) {
					t.Fatal("duplicate removal reported a change")
				}
				if r.Allowed(file) {
					t.Fatal("file still allowed after removal")
				}
				if changed, err := r.addPath(file, nil); err != nil || !changed {
					t.Fatalf("re-registering file: changed=%v, err=%v", changed, err)
				}
				if changed, err := r.addPath(file, nil); err != nil || changed {
					t.Fatalf("duplicate addition: changed=%v, err=%v", changed, err)
				}
				if !reflect.DeepEqual(r.List(), want) {
					t.Fatalf("metadata changed: %v", r.List())
				}
				other := filepath.Join(dir, "other.puml")
				ignored := filepath.Join(dir, "notes.txt")
				outside := filepath.Join(t.TempDir(), "outside.puml")
				for _, path := range []string{other, ignored, outside} {
					writeRegistryFile(t, path)
					if _, err := r.addPath(path, nil); err != nil {
						t.Fatal(err)
					}
				}
				if got := r.Allowed(other); got != tt.wantOtherAllowed {
					t.Errorf("sibling file Allowed(%q) = %v, want %v", other, got, tt.wantOtherAllowed)
				}
				for _, path := range []string{ignored, outside} {
					if r.Allowed(path) {
						t.Errorf("file with unmatched extension or outside source root was allowed: %q", path)
					}
				}
			})
		}
	})
	t.Run("missing path is left to the remove event", func(t *testing.T) {
		dir := t.TempDir()
		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		if changed, err := r.addPath(filepath.Join(dir, "missing.puml"), nil); err != nil || changed {
			t.Fatalf("addPath(missing) = %v, %v, want false, nil", changed, err)
		}
	})
	t.Run("directory add commits only on success", func(t *testing.T) {
		dir := t.TempDir()
		existing := filepath.Join(dir, "existing.puml")
		writeRegistryFile(t, existing)
		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		before := r.List()
		subtree := filepath.Join(dir, "added")
		first := filepath.Join(subtree, "a.puml")
		last := filepath.Join(subtree, "z-nested", "b.puml")
		writeRegistryFile(t, first)
		writeRegistryFile(t, last)
		watchErr := errors.New("watch registration failed")
		var visited []string
		changed, err := r.addPath(subtree, func(path string) error {
			visited = append(visited, path)
			if !reflect.DeepEqual(r.List(), before) {
				t.Fatal("Registry exposed a partial directory update")
			}
			if path == filepath.Dir(last) {
				return watchErr
			}
			return nil
		})
		if changed {
			t.Fatal("failed walk reported a Registry change")
		}
		if !errors.Is(err, watchErr) || !strings.Contains(err.Error(), filepath.Dir(last)) {
			t.Fatalf("expected watch error with failed directory path, got %v", err)
		}
		if !reflect.DeepEqual(visited, []string{subtree, filepath.Dir(last)}) {
			t.Fatalf("unexpected walk order: %v", visited)
		}
		if !reflect.DeepEqual(r.List(), before) {
			t.Fatalf("failed walk changed Registry: %v", r.List())
		}
		if _, err := r.addPath(subtree, nil); err != nil {
			t.Fatal(err)
		}
		if !r.Allowed(first) || !r.Allowed(last) || !r.Allowed(existing) || len(r.List()) != 3 {
			t.Fatalf("successful retry did not commit all entries: %v", r.List())
		}
	})
	t.Run("directory read failure does not commit candidates", func(t *testing.T) {
		dir := t.TempDir()
		subtree := filepath.Join(dir, "added")
		if err := os.MkdirAll(subtree, 0o700); err != nil {
			t.Fatal(err)
		}
		existing := filepath.Join(subtree, "z-existing.md")
		if err := os.WriteFile(existing, []byte("```puml\nAlice -> Bob\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		reg, err := NewRegistry([]string{dir}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		before := reg.List()
		added := filepath.Join(subtree, "a-new.md")
		if err := os.WriteFile(added, []byte("```puml\nBob -> Alice\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		reg.readFile = func(path string) ([]byte, error) {
			if path == existing {
				return nil, os.ErrPermission
			}
			return os.ReadFile(path)
		}
		changed, err := reg.addPath(subtree, nil)
		if changed || !errors.Is(err, os.ErrPermission) || !strings.Contains(err.Error(), existing) {
			t.Fatalf("addPath = %v, %v; want unchanged and path-specific read error", changed, err)
		}
		if got := reg.List(); !reflect.DeepEqual(got, before) {
			t.Fatalf("read failure changed snapshot: %v", got)
		}
		reg.readFile = os.ReadFile
		if changed, err := reg.addPath(subtree, nil); err != nil || !changed {
			t.Fatalf("recovery = %v, %v", changed, err)
		}
		if !reg.Allowed(existing) || !reg.Allowed(added) || len(reg.List()) != 2 {
			t.Fatalf("recovery did not commit both files: %v", reg.List())
		}
		if changed, err := reg.addPath(subtree, nil); err != nil || changed {
			t.Fatalf("unchanged retry = %v, %v", changed, err)
		}
	})
	t.Run("directory scan discards candidates after concurrent removal", func(t *testing.T) {
		dir := t.TempDir()
		reg, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "a-diagram.puml")
		writeRegistryFile(t, path)
		pause := filepath.Join(dir, "z-pause")
		if err := os.Mkdir(pause, 0o700); err != nil {
			t.Fatal(err)
		}
		started := make(chan struct{})
		release := make(chan struct{})
		releaseScan := sync.OnceFunc(func() { close(release) })
		t.Cleanup(releaseScan)
		result := make(chan error, 1)
		go func() {
			_, err := reg.addPath(dir, func(path string) error {
				if path == pause {
					close(started)
					<-release
				}
				return nil
			})
			result <- err
		}()
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("directory scan did not reach pause")
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		removed := make(chan bool, 1)
		go func() { removed <- reg.removePath(path) }()
		select {
		case changed := <-removed:
			if changed {
				t.Fatal("unregistered file removal changed the tree")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("removal blocked on directory scan")
		}
		releaseScan()
		select {
		case err := <-result:
			if err == nil {
				t.Fatal("stale scan succeeded instead of requesting a retry")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("scan did not finish")
		}
		if reg.Allowed(path) {
			t.Fatal("stale scan resurrected removed file")
		}
		if changed, err := reg.addPath(dir, nil); changed || err != nil {
			t.Fatalf("retry = %v, %v; want false, nil", changed, err)
		}
	})
	t.Run("subtree refreshes source-only edits", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "diagram.md")
		write := func(message string) {
			t.Helper()
			if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob: "+message+"\n```"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write("Before")
		reg, err := NewRegistry([]string{dir}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		write("After")
		if changed, err := reg.addPath(dir, nil); err != nil || changed {
			t.Fatalf("source-only update changed tree: %v,%v", changed, err)
		}
		entry, _ := reg.lookup(path)
		if !strings.Contains(string(entry.Diagrams[0].Source), "After") {
			t.Fatal("subtree retained stale source")
		}
	})
	t.Run("directory scan discards stale Markdown sources", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "a-diagram.md")
		write := func(label string) {
			t.Helper()
			if err := os.WriteFile(path, []byte("```puml\nAlice -> Bob: "+label+"\n```"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write("Before")
		pause := filepath.Join(dir, "z-pause")
		if err := os.Mkdir(pause, 0o700); err != nil {
			t.Fatal(err)
		}
		reg, err := NewRegistry([]string{dir}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		started, release := make(chan struct{}), make(chan struct{})
		unblock := sync.OnceFunc(func() { close(release) })
		t.Cleanup(unblock)
		result := make(chan error, 1)
		go func() {
			_, err := reg.addPath(dir, func(child string) error {
				if child == pause {
					close(started)
					<-release
				}
				return nil
			})
			result <- err
		}()
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("scan did not pause")
		}
		write("After")
		if changed, err := reg.Update(path); err != nil || changed {
			t.Fatalf("Update=%v,%v", changed, err)
		}
		unblock()
		select {
		case err := <-result:
			if err == nil {
				t.Fatal("stale scan was committed")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("scan did not finish")
		}
		entry, _ := reg.lookup(path)
		if !strings.Contains(string(entry.Diagrams[0].Source), "After") {
			t.Fatal("stale scan replaced current source")
		}
	})

	t.Run("ignores unrelated paths", func(t *testing.T) {
		root := t.TempDir()
		dir, single := filepath.Join(root, "dir"), filepath.Join(root, "m", "single.puml")
		writeRegistryFile(t, filepath.Join(dir, "a.puml"))
		writeRegistryFile(t, single)
		r, err := NewRegistry([]string{dir, single}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		var paths []string
		for _, name := range []string{"a", "z"} {
			outside := filepath.Join(root, name)
			file := filepath.Join(outside, "sub", "b.puml")
			writeRegistryFile(t, file)
			paths = append(paths, outside, file, filepath.Join(outside, "missing.puml"))
		}

		for _, path := range paths {
			before, revision := r.List(), r.revision
			changed, err := r.addPath(path, func(visited string) error {
				t.Errorf("visited %s", visited)
				return nil
			})
			if changed || err != nil {
				t.Errorf("addPath(%s) = %v, %v; want false, nil", path, changed, err)
			}
			if r.revision != revision {
				t.Errorf("addPath(%s) moved the revision from %d to %d", path, revision, r.revision)
			}
			if got := r.List(); !reflect.DeepEqual(got, before) {
				t.Errorf("addPath(%s) changed the list to %v", path, got)
			}
		}
	})

	t.Run("stat results", func(t *testing.T) {
		dir := t.TempDir()
		file := filepath.Join(dir, "a.puml")
		writeRegistryFile(t, file)
		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		if changed, err := r.addPath(filepath.Join(dir, "missing.puml"), nil); changed || err != nil {
			t.Errorf("a path that is gone: %v, %v; want false, nil", changed, err)
		}
		changed, err := r.addPath(filepath.Join(file, "below.puml"), nil)
		if changed || err == nil || errors.Is(err, os.ErrNotExist) {
			t.Errorf("a path below a file: %v, %v; want false and the error of stat", changed, err)
		}
	})

	t.Run("directory scan notices every update", func(t *testing.T) {
		for _, tt := range []struct {
			name                         string
			refreshes, updates, removals int
		}{
			{"refresh", 1, 0, 0},
			{"refresh and removal", 1, 0, 1},
			{"update and removal", 0, 1, 1},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				r, err := NewRegistry([]string{dir}, []string{".puml"})
				if err != nil {
					t.Fatal(err)
				}
				added := filepath.Join(dir, "added", "a.puml")
				writeRegistryFile(t, added)
				changed, err := r.addPath(filepath.Dir(added), func(string) error {
					for range tt.refreshes {
						if err := r.Refresh(); err != nil {
							t.Error(err)
						}
					}
					for range tt.updates {
						if _, err := r.Update(filepath.Join(dir, "other.puml")); err != nil {
							t.Error(err)
						}
					}
					for range tt.removals {
						r.removePath(filepath.Join(dir, "other.puml.gone"))
					}
					return nil
				})
				if changed || err == nil || !strings.Contains(err.Error(), "retry required") {
					t.Errorf("addPath = %v, %v; want false and a request to retry", changed, err)
				}
			})
		}
	})

	t.Run("ignores a folder in place of a file source", func(t *testing.T) {
		source := filepath.Join(t.TempDir(), "a.puml")
		writeRegistryFile(t, source)
		r, err := NewRegistry([]string{source}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(source); err != nil {
			t.Fatal(err)
		}
		inner := filepath.Join(source, "inner.puml")
		writeRegistryFile(t, inner)
		changed, err := r.addPath(source, func(visited string) error {
			t.Errorf("visited %s", visited)
			return nil
		})
		if changed || err != nil {
			t.Errorf("addPath = %v, %v; want false, nil", changed, err)
		}
		if r.Allowed(inner) {
			t.Error("a file below the former file source was registered")
		}
	})

	t.Run("directory scan reports an unreadable folder", func(t *testing.T) {
		dir := t.TempDir()
		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		added := filepath.Join(dir, "added")
		gone := filepath.Join(added, "gone")
		writeRegistryFile(t, filepath.Join(added, "a.puml"))
		writeRegistryFile(t, filepath.Join(gone, "b.puml"))
		changed, err := r.addPath(added, func(path string) error {
			if path == gone {
				return os.RemoveAll(gone)
			}
			return nil
		})
		if changed || !errors.Is(err, os.ErrNotExist) || !strings.HasPrefix(err.Error(), "scan "+strconv.Quote(gone)+": ") {
			t.Errorf("addPath = %v, %v; want false and the folder that could not be scanned", changed, err)
		}
		if got := r.List(); len(got) != 0 {
			t.Errorf("a failed scan registered %v", got)
		}
	})

	t.Run("directory scan reports changes", func(t *testing.T) {
		markdown := func(title string) []byte {
			return []byte("```puml\ntitle " + title + "\nAlice -> Bob\n```\n")
		}
		dir := t.TempDir()
		doc := filepath.Join(dir, "doc.md")
		if err := os.WriteFile(doc, markdown("Before"), 0o600); err != nil {
			t.Fatal(err)
		}
		for i := range 30 {
			writeRegistryFile(t, filepath.Join(dir, fmt.Sprintf("kept%02d.puml", i)))
		}
		r, err := NewRegistry([]string{dir}, []string{".puml", ".md"})
		if err != nil {
			t.Fatal(err)
		}

		revision := r.revision
		if changed, err := r.addPath(dir, nil); changed || err != nil {
			t.Fatalf("nothing changed: addPath = %v, %v; want false, nil", changed, err)
		}
		if r.revision != revision+1 {
			t.Errorf("revision moved from %d to %d, want one step", revision, r.revision)
		}
		if err := os.Remove(doc); err != nil {
			t.Fatal(err)
		}
		if !r.removePath(doc) {
			t.Fatal("the Markdown file was not registered")
		}
		revision = r.revision
		if changed, err := r.addPath(dir, nil); changed || err != nil {
			t.Fatalf("only diagram files: addPath = %v, %v; want false, nil", changed, err)
		}
		if r.revision != revision {
			t.Errorf("revision moved from %d to %d although nothing was published", revision, r.revision)
		}

		if err := os.WriteFile(doc, markdown("Before"), 0o600); err != nil {
			t.Fatal(err)
		}
		if changed, err := r.addPath(dir, nil); !changed || err != nil {
			t.Fatalf("a new file: addPath = %v, %v; want true, nil", changed, err)
		}
		if err := os.WriteFile(doc, markdown("After"), 0o600); err != nil {
			t.Fatal(err)
		}
		if changed, err := r.addPath(dir, nil); !changed || err != nil {
			t.Fatalf("a new title: addPath = %v, %v; want true, nil", changed, err)
		}
		entry, ok := r.lookup(doc)
		if !ok || len(entry.Diagrams) != 1 || entry.Diagrams[0].Title != "After" {
			t.Errorf("lookup = %+v, %v; want the new title", entry, ok)
		}
	})
}

func TestRegistry_List(t *testing.T) {
	t.Run("does not share mutable data", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "diagram.md")
		if err := os.WriteFile(path, []byte("```puml\ntitle Original\nAlice -> Bob\n```"), 0o600); err != nil {
			t.Fatal(err)
		}
		reg, err := NewRegistry([]string{path}, []string{".md"})
		if err != nil {
			t.Fatal(err)
		}
		entries := reg.List()
		if entries[0].Diagrams[0].Source != nil {
			t.Fatal("List exposes cached sources")
		}
		entries[0].Diagrams[0].Title = "mutated"
		entry, _ := reg.lookup(path)
		entry.Diagrams[0].Title = "mutated"
		entry.Diagrams[0].Source[0] = '!'
		next, _ := reg.lookup(path)
		if next.Diagrams[0].Title != "Original" || next.Diagrams[0].Source[0] != '@' {
			t.Fatal("caller mutated Registry snapshot")
		}
	})

	t.Run("orders by source, then by path", func(t *testing.T) {
		root := t.TempDir()
		first, second := filepath.Join(root, "a"), filepath.Join(root, "b")
		var want []FileEntry
		for _, source := range []string{first, second} {
			prefix := "z"
			if source == second {
				prefix = "a"
			}
			for i := range 30 {
				name := fmt.Sprintf("%s%02d.puml", prefix, i)
				path := filepath.Join(source, name)
				writeRegistryFile(t, path)
				want = append(want, FileEntry{Path: path, Rel: name, Name: name, Source: source})
			}
		}
		r, err := NewRegistry([]string{second, first}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		if got := r.List(); !reflect.DeepEqual(got, want) {
			t.Errorf("List() = %v\nwant     %v", got, want)
		}
	})

	t.Run("entries marshal to the JSON of the API", func(t *testing.T) {
		for _, tt := range []struct {
			name  string
			entry FileEntry
			want  string
		}{
			{"diagram file", FileEntry{Path: "/src/a.puml", Rel: "a.puml", Name: "a.puml", Source: "/src"}, `{"path":"/src/a.puml","rel":"a.puml","name":"a.puml","source":"/src"}`},
			{"markdown file", FileEntry{Path: "/src/a.md", Rel: "a.md", Name: "a.md", Source: "/src", Diagrams: []MarkdownDiagram{{Line: 3, Title: "Login", Source: []byte("@startuml\n@enduml\n")}, {Line: 9}}}, `{"path":"/src/a.md","rel":"a.md","name":"a.md","source":"/src","diagrams":[{"line":3,"title":"Login"},{"line":9}]}`},
		} {
			t.Run(tt.name, func(t *testing.T) {
				got, err := json.Marshal(tt.entry)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != tt.want {
					t.Errorf("got  %s\nwant %s", got, tt.want)
				}
			})
		}
	})
}

func TestRegistry_addPathContext(t *testing.T) {
	t.Run("stops on a canceled context", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "a.puml")
		writeRegistryFile(t, path)
		r, err := NewRegistry([]string{dir}, []string{".puml"})
		if err != nil {
			t.Fatal(err)
		}
		if !r.removePath(path) {
			t.Fatal("the file was not registered")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		updated, updateErr := r.updatePath(ctx, path)
		added, addErr := r.addPathContext(ctx, path, nil)
		for _, got := range []struct {
			name    string
			changed bool
			err     error
		}{
			{"updatePath", updated, updateErr},
			{"addPathContext", added, addErr},
		} {
			if got.changed || !errors.Is(got.err, context.Canceled) {
				t.Errorf("%s = %v, %v; want false, context.Canceled", got.name, got.changed, got.err)
			}
		}
		if r.Allowed(path) {
			t.Error("the file was registered although the context was canceled")
		}
	})

	t.Run("directory scan stops when canceled", func(t *testing.T) {
		for _, tt := range []struct {
			name        string
			below       []string
			wantVisited int
		}{
			{"with more to scan", []string{"b/x.puml", "c/y.puml"}, 2},
			{"at the last folder", nil, 1},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				r, err := NewRegistry([]string{dir}, []string{".puml"})
				if err != nil {
					t.Fatal(err)
				}
				added := filepath.Join(dir, "added")
				if err := os.Mkdir(added, 0o700); err != nil {
					t.Fatal(err)
				}
				for _, name := range tt.below {
					writeRegistryFile(t, filepath.Join(added, filepath.FromSlash(name)))
				}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				visited := 0
				changed, err := r.addPathContext(ctx, added, func(path string) error {
					visited++
					if visited == tt.wantVisited {
						cancel()
					}
					return nil
				})
				if changed || !errors.Is(err, context.Canceled) {
					t.Errorf("addPathContext = %v, %v; want false, context.Canceled", changed, err)
				}
				if visited != tt.wantVisited {
					t.Errorf("visited %d folders, want %d", visited, tt.wantVisited)
				}
				if got := r.List(); len(got) != 0 {
					t.Errorf("a canceled scan registered %v", got)
				}
			})
		}
	})
}

func Test_isSameTreeEntry(t *testing.T) {
	diagrams := []MarkdownDiagram{{Line: 5, Title: "m", Source: []byte("a")}}
	base := FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: diagrams}
	for _, tt := range []struct {
		name  string
		other FileEntry
		want  bool
	}{
		{"identical", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: []MarkdownDiagram{{Line: 5, Title: "m", Source: []byte("a")}}}, true},
		{"diagram source edited", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: []MarkdownDiagram{{Line: 5, Title: "m", Source: []byte("b")}}}, true},
		{"path before", FileEntry{Path: "/a", Rel: "m", Name: "m", Source: "/m", Diagrams: diagrams}, false},
		{"path after", FileEntry{Path: "/z", Rel: "m", Name: "m", Source: "/m", Diagrams: diagrams}, false},
		{"rel before", FileEntry{Path: "/m/p", Rel: "a", Name: "m", Source: "/m", Diagrams: diagrams}, false},
		{"rel after", FileEntry{Path: "/m/p", Rel: "z", Name: "m", Source: "/m", Diagrams: diagrams}, false},
		{"name before", FileEntry{Path: "/m/p", Rel: "m", Name: "a", Source: "/m", Diagrams: diagrams}, false},
		{"name after", FileEntry{Path: "/m/p", Rel: "m", Name: "z", Source: "/m", Diagrams: diagrams}, false},
		{"source before", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/a", Diagrams: diagrams}, false},
		{"source after", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/z", Diagrams: diagrams}, false},
		{"diagram line before", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: []MarkdownDiagram{{Line: 4, Title: "m", Source: []byte("a")}}}, false},
		{"diagram line after", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: []MarkdownDiagram{{Line: 6, Title: "m", Source: []byte("a")}}}, false},
		{"diagram title before", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: []MarkdownDiagram{{Line: 5, Title: "a", Source: []byte("a")}}}, false},
		{"diagram title after", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: []MarkdownDiagram{{Line: 5, Title: "z", Source: []byte("a")}}}, false},
		{"diagram added", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: []MarkdownDiagram{{Line: 5, Title: "m", Source: []byte("a")}, {Line: 9}}}, false},
		{"diagrams removed", FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m"}, false},
		{"everything but the diagrams", FileEntry{Path: "/z", Rel: "z", Name: "z", Source: "/z", Diagrams: diagrams}, false},
		{"everything but the name", FileEntry{Path: "/z", Rel: "z", Name: "m", Source: "/z"}, false},
		{"everything but the source", FileEntry{Path: "/z", Rel: "z", Name: "z", Source: "/m"}, false},
		{"path and rel", FileEntry{Path: "/z", Rel: "z", Name: "m", Source: "/m", Diagrams: diagrams}, false},
		{"rel and name", FileEntry{Path: "/m/p", Rel: "z", Name: "z", Source: "/m", Diagrams: diagrams}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, pair := range [][2]FileEntry{{base, tt.other}, {tt.other, base}} {
				if got := isSameTreeEntry(pair[0], pair[1]); got != tt.want {
					t.Errorf("isSameTreeEntry(%+v, %+v) = %v, want %v", pair[0], pair[1], got, tt.want)
				}
			}
		})
	}
}

func Test_containsPath(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "work", "docs")
	for _, tt := range []struct {
		name string
		path string
		want bool
	}{
		{"the root itself", root, true},
		{"a file below", filepath.Join(root, "a.puml"), true},
		{"a nested file", filepath.Join(root, "sub", "a.puml"), true},
		{"a name that starts with dots", filepath.Join(root, "..a.puml"), true},
		{"the parent", filepath.Dir(root), false},
		{"a sibling", filepath.Join(filepath.Dir(root), "other", "a.puml"), false},
		{"a sibling with the same prefix", root + "-old", false},
		{"a relative path", filepath.Join("docs", "a.puml"), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsPath(root, tt.path); got != tt.want {
				t.Errorf("containsPath(%q, %q) = %v, want %v", root, tt.path, got, tt.want)
			}
		})
	}
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	out, flags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(out)
		log.SetFlags(flags)
	})
	return &buf
}

func benchmarkRegistry(b *testing.B, files, diagrams int) (*Registry, string) {
	b.Helper()
	dir := b.TempDir()
	source := benchmarkMarkdown(diagrams)
	for i := 0; i < files; i++ {
		path := filepath.Join(dir, fmt.Sprintf("diagram-%05d.md", i))
		if err := os.WriteFile(path, source, 0o600); err != nil {
			b.Fatal(err)
		}
	}
	registry, err := NewRegistry([]string{dir}, []string{".md"})
	if err != nil {
		b.Fatal(err)
	}
	if got := len(registry.List()); got != files {
		b.Fatalf("registered %d files, want %d", got, files)
	}
	return registry, filepath.Join(dir, "diagram-00000.md")
}

func BenchmarkRegistryUpdate(b *testing.B) {
	for _, files := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("files=%d/diagrams=10", files), func(b *testing.B) {
			registry, path := benchmarkRegistry(b, files, 10)
			updated := bytes.ReplaceAll(benchmarkMarkdown(10), []byte("request"), []byte("updated"))
			if err := os.WriteFile(path, updated, 0o600); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := registry.Update(path); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkRegistryList(b *testing.B) {
	for _, files := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("files=%d/diagrams=10", files), func(b *testing.B) {
			registry, _ := benchmarkRegistry(b, files, 10)
			b.ReportAllocs()
			for b.Loop() {
				registry.List()
			}
		})
	}
}

func TestRegistry_includeRoot(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	file := filepath.Join(sub, "a.puml")
	writeRegistryFile(t, file)
	tests := map[string]struct {
		sources []string
		want    string
	}{
		"file only":          {[]string{file}, sub},
		"folder then file":   {[]string{dir, file}, dir},
		"file then folder":   {[]string{file, dir}, dir},
		"folder then nested": {[]string{dir, sub}, dir},
		"nested then folder": {[]string{sub, dir}, dir},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r, err := NewRegistry(tt.sources, []string{".puml"})
			if err != nil {
				t.Fatal(err)
			}
			entry, ok := r.lookup(file)
			if !ok {
				t.Fatal("file is not registered")
			}
			if got := r.includeRoot(entry); got != tt.want {
				t.Errorf("includeRoot = %q, want %q", got, tt.want)
			}
		})
	}
}
