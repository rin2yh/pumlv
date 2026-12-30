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
	"testing"
)

// captureLog returns what the standard logger writes during the test.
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

func TestFileEntryJSON(t *testing.T) {
	for _, tt := range []struct {
		name  string
		entry FileEntry
		want  string
	}{
		{
			name:  "diagram file",
			entry: FileEntry{Path: "/src/a.puml", Rel: "a.puml", Name: "a.puml", Source: "/src"},
			want:  `{"path":"/src/a.puml","rel":"a.puml","name":"a.puml","source":"/src"}`,
		},
		{
			name: "markdown file",
			entry: FileEntry{Path: "/src/a.md", Rel: "a.md", Name: "a.md", Source: "/src", Diagrams: []MarkdownDiagram{
				{Line: 3, Title: "Login", Source: []byte("@startuml\n@enduml\n")},
				{Line: 9},
			}},
			want: `{"path":"/src/a.md","rel":"a.md","name":"a.md","source":"/src","diagrams":[{"line":3,"title":"Login"},{"line":9}]}`,
		},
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
}

func TestNewRegistryNormalizesExtensions(t *testing.T) {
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
}

// List orders by source first, then by the path below it.
func TestRegistryListOrder(t *testing.T) {
	root := t.TempDir()
	first, second := filepath.Join(root, "a"), filepath.Join(root, "b")
	var want []FileEntry
	for _, source := range []string{first, second} {
		// The names of the first source sort after those of the second. There
		// are enough of them that a wrong order does not come out right by chance.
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
}

func TestRegistryRefreshSkipsDirectoriesNamedLikeDiagrams(t *testing.T) {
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
}

func TestRegistryRefreshLogsWhatItSkips(t *testing.T) {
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
}

func TestIsSameTreeEntry(t *testing.T) {
	base := FileEntry{Path: "/m/p", Rel: "m", Name: "m", Source: "/m", Diagrams: []MarkdownDiagram{
		{Line: 5, Title: "m", Source: []byte("a")},
	}}
	for _, tt := range []struct {
		name   string
		change func(*FileEntry)
		want   bool
	}{
		{"identical", func(*FileEntry) {}, true},
		{"diagram source edited", func(e *FileEntry) { e.Diagrams[0].Source = []byte("b") }, true},
		{"path before", func(e *FileEntry) { e.Path = "/a" }, false},
		{"path after", func(e *FileEntry) { e.Path = "/z" }, false},
		{"rel before", func(e *FileEntry) { e.Rel = "a" }, false},
		{"rel after", func(e *FileEntry) { e.Rel = "z" }, false},
		{"name before", func(e *FileEntry) { e.Name = "a" }, false},
		{"name after", func(e *FileEntry) { e.Name = "z" }, false},
		{"source before", func(e *FileEntry) { e.Source = "/a" }, false},
		{"source after", func(e *FileEntry) { e.Source = "/z" }, false},
		{"diagram line before", func(e *FileEntry) { e.Diagrams[0].Line = 4 }, false},
		{"diagram line after", func(e *FileEntry) { e.Diagrams[0].Line = 6 }, false},
		{"diagram title before", func(e *FileEntry) { e.Diagrams[0].Title = "a" }, false},
		{"diagram title after", func(e *FileEntry) { e.Diagrams[0].Title = "z" }, false},
		{"diagram added", func(e *FileEntry) { e.Diagrams = append(e.Diagrams, MarkdownDiagram{Line: 9}) }, false},
		{"diagrams removed", func(e *FileEntry) { e.Diagrams = nil }, false},
		{"everything but the diagrams", func(e *FileEntry) {
			*e = FileEntry{Path: "/z", Rel: "z", Name: "z", Source: "/z", Diagrams: e.Diagrams}
		}, false},
		{"everything but the name", func(e *FileEntry) {
			*e = FileEntry{Path: "/z", Rel: "z", Name: e.Name, Source: "/z"}
		}, false},
		{"everything but the source", func(e *FileEntry) {
			*e = FileEntry{Path: "/z", Rel: "z", Name: "z", Source: e.Source}
		}, false},
		{"path and rel", func(e *FileEntry) { e.Path, e.Rel = "/z", "z" }, false},
		{"rel and name", func(e *FileEntry) { e.Rel, e.Name = "z", "z" }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			other := base
			other.Diagrams = append([]MarkdownDiagram(nil), base.Diagrams...)
			tt.change(&other)
			if got := isSameTreeEntry(base, other); got != tt.want {
				t.Errorf("isSameTreeEntry(%+v, %+v) = %v, want %v", base, other, got, tt.want)
			}
			if got := isSameTreeEntry(other, base); got != tt.want {
				t.Errorf("isSameTreeEntry(%+v, %+v) = %v, want %v", other, base, got, tt.want)
			}
		})
	}
}

func TestContainsPath(t *testing.T) {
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

func TestRegistryStopsOnCanceledContext(t *testing.T) {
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
	for name, add := range map[string]func() (bool, error){
		"updatePath":     func() (bool, error) { return r.updatePath(ctx, path) },
		"addPathContext": func() (bool, error) { return r.addPathContext(ctx, path, nil) },
	} {
		t.Run(name, func(t *testing.T) {
			changed, err := add()
			if changed || !errors.Is(err, context.Canceled) {
				t.Errorf("got %v, %v; want false, context.Canceled", changed, err)
			}
			if r.Allowed(path) {
				t.Error("the file was registered although the context was canceled")
			}
		})
	}
}

// Paths that no source covers are left alone: they are not scanned, and they
// do not make a scan that is under way start over.
func TestRegistryAddPathIgnoresUnrelatedPaths(t *testing.T) {
	// The file source lies between the two folders that no source covers.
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
}

func TestRegistryAddPathStatResults(t *testing.T) {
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
	// A file is not a directory, so nothing below it can be read.
	changed, err := r.addPath(filepath.Join(file, "below.puml"), nil)
	if changed || err == nil || errors.Is(err, os.ErrNotExist) {
		t.Errorf("a path below a file: %v, %v; want false and the error of stat", changed, err)
	}
}

// A scan publishes nothing when the registry changed under it, however the
// change came about.
func TestRegistryDirectoryScanNoticesEveryUpdate(t *testing.T) {
	for name, update := range map[string]func(t *testing.T, r *Registry, path string){
		"refresh": func(t *testing.T, r *Registry, _ string) {
			if err := r.Refresh(); err != nil {
				t.Error(err)
			}
		},
		"refresh and removal": func(t *testing.T, r *Registry, path string) {
			if err := r.Refresh(); err != nil {
				t.Error(err)
			}
			r.removePath(path + ".gone")
		},
		"update and removal": func(t *testing.T, r *Registry, path string) {
			if _, err := r.Update(path); err != nil {
				t.Error(err)
			}
			r.removePath(path + ".gone")
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			r, err := NewRegistry([]string{dir}, []string{".puml"})
			if err != nil {
				t.Fatal(err)
			}
			added := filepath.Join(dir, "added", "a.puml")
			writeRegistryFile(t, added)
			changed, err := r.addPath(filepath.Dir(added), func(string) error {
				update(t, r, filepath.Join(dir, "other.puml"))
				return nil
			})
			if changed || err == nil || !strings.Contains(err.Error(), "retry required") {
				t.Errorf("addPath = %v, %v; want false and a request to retry", changed, err)
			}
		})
	}
}

// A file source that has become a folder is not scanned.
func TestRegistryAddPathIgnoresFolderInPlaceOfFileSource(t *testing.T) {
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
}

func TestRegistryDirectoryScanStopsWhenCanceled(t *testing.T) {
	for _, tt := range []struct {
		name string
		// below is what the folder holds besides the folder the scan is canceled in.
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
				// Cancel in the last folder there is: "added" itself, or "b".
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
}

func TestRegistryDirectoryScanReportsUnreadableFolder(t *testing.T) {
	dir := t.TempDir()
	r, err := NewRegistry([]string{dir}, []string{".puml"})
	if err != nil {
		t.Fatal(err)
	}
	added := filepath.Join(dir, "added")
	gone := filepath.Join(added, "gone")
	writeRegistryFile(t, filepath.Join(added, "a.puml"))
	writeRegistryFile(t, filepath.Join(gone, "b.puml"))
	// The folder is removed after the scan has seen it and before it is read.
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
}

func TestRegistryDirectoryScanReportsChanges(t *testing.T) {
	markdown := func(title string) []byte {
		return []byte("```puml\ntitle " + title + "\nAlice -> Bob\n```\n")
	}
	dir := t.TempDir()
	doc := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(doc, markdown("Before"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Many unchanged files, so that the one change is not reported by chance.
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
	// The Markdown file is published again for its sources, and that is all.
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
}
