package server

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/rin2yh/pumlv/internal/fileformat"
)

type FileEntry struct {
	Path     string            `json:"path"`
	Rel      string            `json:"rel"`
	Name     string            `json:"name"`
	Source   string            `json:"source"`
	Diagrams []MarkdownDiagram `json:"diagrams,omitempty"`
}

type Registry struct {
	filesMu        sync.RWMutex
	updateSerialMu sync.Mutex
	revision       uint64
	sources        []sourceRoot
	exts           map[string]struct{}
	files          map[string]FileEntry
	readFile       func(string) ([]byte, error)
}

type sourceRoot struct {
	path  string
	isDir bool
}

func NewRegistry(inputs []string, exts []string) (*Registry, error) {
	extMap := make(map[string]struct{}, len(exts))
	for _, e := range exts {
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		extMap[strings.ToLower(e)] = struct{}{}
	}

	r := &Registry{
		exts:     extMap,
		files:    map[string]FileEntry{},
		readFile: os.ReadFile,
	}
	for _, in := range inputs {
		abs, err := filepath.Abs(in)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}
		r.sources = append(r.sources, sourceRoot{path: abs, isDir: info.IsDir()})
	}
	if err := r.Refresh(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Registry) Refresh() error {
	r.updateSerialMu.Lock()
	defer r.updateSerialMu.Unlock()
	next := map[string]FileEntry{}
	for _, s := range r.sources {
		if s.isDir {
			err := filepath.WalkDir(s.path, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					log.Printf("skip unreadable path %q during registry refresh: %v", path, err)
					return nil
				}
				if d.IsDir() {
					return nil
				}
				entry, ok, err := r.fileEntry(path)
				if err != nil {
					log.Printf("skip unreadable file %q during registry refresh: %v", path, err)
					return nil
				}
				if ok {
					next[path] = entry
				}
				return nil
			})
			if err != nil {
				return err
			}
		} else {
			entry, ok, err := r.fileEntry(s.path)
			if err != nil {
				log.Printf("skip unreadable file %q during registry refresh: %v", s.path, err)
				continue
			}
			if ok {
				next[s.path] = entry
			}
		}
	}
	r.filesMu.Lock()
	r.files = next
	r.revision++
	r.filesMu.Unlock()
	return nil
}

func (r *Registry) List() []FileEntry {
	r.filesMu.RLock()
	defer r.filesMu.RUnlock()
	out := make([]FileEntry, 0, len(r.files))
	for _, f := range r.files {
		diagrams := make([]MarkdownDiagram, len(f.Diagrams))
		for i, diagram := range f.Diagrams {
			diagrams[i] = MarkdownDiagram{Line: diagram.Line, Title: diagram.Title}
		}
		if len(diagrams) > 0 {
			f.Diagrams = diagrams
		}
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source < out[j].Source
		}
		return out[i].Rel < out[j].Rel
	})
	return out
}

func (r *Registry) Allowed(path string) bool {
	r.filesMu.RLock()
	defer r.filesMu.RUnlock()
	_, ok := r.files[path]
	return ok
}

func (r *Registry) matchExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	_, ok := r.exts[ext]
	return ok
}

func (r *Registry) lookup(path string) (FileEntry, bool) {
	r.filesMu.RLock()
	defer r.filesMu.RUnlock()
	entry, ok := r.files[path]
	entry.Diagrams = slices.Clone(entry.Diagrams)
	for i := range entry.Diagrams {
		entry.Diagrams[i].Source = bytes.Clone(entry.Diagrams[i].Source)
	}
	return entry, ok
}

func (r *Registry) includeRoot(entry FileEntry) string {
	root := entry.Source
	for _, s := range r.sources {
		if s.isDir && containsPath(s.path, root) {
			root = s.path
		}
	}
	return root
}

func isSameTreeEntry(a, b FileEntry) bool {
	return a.Path == b.Path && a.Rel == b.Rel && a.Name == b.Name && a.Source == b.Source &&
		slices.EqualFunc(a.Diagrams, b.Diagrams, func(a, b MarkdownDiagram) bool { return a.Line == b.Line && a.Title == b.Title })
}

func (r *Registry) Update(path string) (bool, error) {
	return r.updatePath(context.Background(), path)
}

func (r *Registry) updatePath(ctx context.Context, path string) (bool, error) {
	r.updateSerialMu.Lock()
	defer r.updateSerialMu.Unlock()

	entry, isAllowed, err := r.fileEntry(path)
	if err != nil {
		return false, err
	}
	r.filesMu.Lock()
	defer r.filesMu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	r.revision++
	previous, wasAllowed := r.files[path]
	if !isAllowed {
		delete(r.files, path)
		return wasAllowed, nil
	}
	r.files[path] = entry
	return !wasAllowed || !isSameTreeEntry(previous, entry), nil
}

func createFileEntry(path, source string) FileEntry {
	rel, _ := filepath.Rel(source, path)
	return FileEntry{Path: path, Rel: rel, Name: filepath.Base(path), Source: source}
}

func containsPath(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (r *Registry) addPath(path string, onDir func(string) error) (bool, error) {
	return r.addPathContext(context.Background(), path, onDir)
}

func (r *Registry) addPathContext(ctx context.Context, path string, onDir func(string) error) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	var directorySource bool
	var relevant bool
	for _, s := range r.sources {
		if s.isDir && containsPath(s.path, path) {
			directorySource = true
			relevant = true
		} else if !s.isDir && s.path == path {
			relevant = true
		}
	}
	if !relevant {
		return false, nil
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.IsDir() {
		return r.updatePath(ctx, path)
	}
	if !directorySource {
		return false, nil
	}

	r.filesMu.RLock()
	revision := r.revision
	r.filesMu.RUnlock()
	next := map[string]FileEntry{}
	err = filepath.WalkDir(path, func(child string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return fmt.Errorf("scan %q: %w", child, err)
		}
		if d.IsDir() {
			if onDir != nil {
				if err := onDir(child); err != nil {
					return fmt.Errorf("watch directory %q: %w", child, err)
				}
			}
			return nil
		}
		entry, ok, err := r.fileEntry(child)
		if err != nil {
			return err
		}
		if ok {
			next[child] = entry
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	r.updateSerialMu.Lock()
	defer r.updateSerialMu.Unlock()
	r.filesMu.Lock()
	defer r.filesMu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if revision != r.revision {
		return false, fmt.Errorf("registry changed while scanning %q; retry required", path)
	}
	changed, published := false, false
	for path, entry := range next {
		old, ok := r.files[path]
		treeChanged := !ok || !isSameTreeEntry(old, entry)
		changed = changed || treeChanged
		if treeChanged || len(entry.Diagrams) > 0 {
			r.files[path] = entry
			published = true
		}
	}
	if published {
		r.revision++
	}
	return changed, nil
}

func (r *Registry) fileEntry(path string) (FileEntry, bool, error) {
	var entry FileEntry
	found := false
	for _, s := range r.sources {
		if s.isDir && containsPath(s.path, path) {
			entry = createFileEntry(path, s.path)
			found = true
		} else if !s.isDir && s.path == path {
			entry = createFileEntry(path, filepath.Dir(path))
			found = true
		}
	}
	if !found {
		return FileEntry{}, false, nil
	}
	if !r.matchExt(path) {
		return FileEntry{}, false, nil
	}
	if !fileformat.IsMarkdown(path) {
		return entry, true, nil
	}
	data, err := r.readFile(path)
	if err != nil {
		return FileEntry{}, false, fmt.Errorf("read Markdown %q: %w", path, err)
	}
	entry.Diagrams = extractMarkdownDiagrams(data)
	return entry, len(entry.Diagrams) > 0, nil
}

func (r *Registry) removePath(path string) bool {
	r.updateSerialMu.Lock()
	defer r.updateSerialMu.Unlock()
	r.filesMu.Lock()
	defer r.filesMu.Unlock()
	r.revision++
	if _, ok := r.files[path]; ok {
		delete(r.files, path)
		return true
	}
	changed := false
	for child := range r.files {
		if containsPath(path, child) {
			delete(r.files, child)
			changed = true
		}
	}
	return changed
}
