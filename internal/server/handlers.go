package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rin2yh/pumlv/internal/fileformat"
	"github.com/rin2yh/pumlv/internal/static"
)

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/files", s.handleFiles)
	mux.HandleFunc("/api/file", s.handleFile)
	mux.HandleFunc("/api/render", s.handleRender)
	mux.HandleFunc("/api/events", s.handleEvents)
	mux.Handle("/", s.handleStatic())
}

func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.registry.List()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	data, _, ok := s.readSource(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	data, entry, ok := s.readSource(w, r)
	if !ok {
		return
	}
	svg, err := s.renderer.Render(r.Context(), Diagram{Source: string(data), Root: s.registry.includeRoot(entry), Dir: filepath.Dir(entry.Path)})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(svg)
}

func (s *Server) readSource(w http.ResponseWriter, r *http.Request) ([]byte, FileEntry, bool) {
	query := r.URL.Query()
	p := query.Get("path")
	if p == "" {
		http.Error(w, "path is required", http.StatusBadRequest)
		return nil, FileEntry{}, false
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return nil, FileEntry{}, false
	}
	entry, allowed := s.registry.lookup(abs)
	if !allowed {
		http.Error(w, "file not allowed", http.StatusForbidden)
		return nil, FileEntry{}, false
	}
	if !fileformat.IsMarkdown(entry.Path) {
		data, err := os.ReadFile(entry.Path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return nil, FileEntry{}, false
		}
		return data, entry, true
	}

	diagrams := entry.Diagrams
	if len(diagrams) == 0 {
		http.Error(w, "no PlantUML block", http.StatusNotFound)
		return nil, FileEntry{}, false
	}
	if !query.Has("line") {
		return diagrams[0].Source, entry, true
	}
	line, err := strconv.Atoi(query.Get("line"))
	if err != nil || line < 1 {
		http.Error(w, "invalid diagram line", http.StatusBadRequest)
		return nil, FileEntry{}, false
	}
	for _, diagram := range diagrams {
		if diagram.Line == line {
			return diagram.Source, entry, true
		}
	}
	http.Error(w, "PlantUML block not found", http.StatusNotFound)
	return nil, FileEntry{}, false
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	client := s.hub.Subscribe()
	defer s.hub.Unsubscribe(client)

	if _, err := fmt.Fprintf(w, "event: hello\ndata: {}\n\n"); err != nil {
		return
	}
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case ev, open := <-client:
			if !open {
				return
			}
			payload, err := json.Marshal(ev.Data)
			if err != nil {
				continue
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Name, payload); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) handleStatic() http.Handler {
	sub, err := fs.Sub(static.Frontend, "dist")
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "static assets unavailable: "+err.Error(), http.StatusInternalServerError)
		})
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" {
			if _, err := fs.Stat(sub, path); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
			if filepath.Ext(path) != "" {
				http.NotFound(w, r)
				return
			}
		}
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})
}
