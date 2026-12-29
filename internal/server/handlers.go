package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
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
	data, _, err := s.readSource(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), err.status)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	data, entry, srcErr := s.readSource(r.URL.Query())
	if srcErr != nil {
		http.Error(w, srcErr.Error(), srcErr.status)
		return
	}
	// The diagram can include the files below its source root: the watched
	// folder, or the folder of a file that was named on its own.
	svg, err := s.renderer.Render(r.Context(), Diagram{Source: string(data), Root: entry.Source, Dir: filepath.Dir(entry.Path)})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(svg)
}

type sourceError struct {
	status  int
	message string
}

func (e *sourceError) Error() string { return e.message }

// readSource returns the PlantUML source that the path and line parameters
// select, and the entry of its file. Only files in the registry can be read.
func (s *Server) readSource(query url.Values) ([]byte, FileEntry, *sourceError) {
	p := query.Get("path")
	if p == "" {
		return nil, FileEntry{}, &sourceError{http.StatusBadRequest, "path is required"}
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return nil, FileEntry{}, &sourceError{http.StatusBadRequest, err.Error()}
	}
	entry, allowed := s.registry.lookup(abs)
	if !allowed {
		return nil, FileEntry{}, &sourceError{http.StatusForbidden, "file not allowed"}
	}
	if !fileformat.IsMarkdown(entry.Path) {
		// Read the path that the registry holds, not the one from the request.
		data, err := os.ReadFile(entry.Path)
		if err != nil {
			return nil, FileEntry{}, &sourceError{http.StatusNotFound, err.Error()}
		}
		return data, entry, nil
	}

	diagrams := entry.Diagrams
	if len(diagrams) == 0 {
		return nil, FileEntry{}, &sourceError{http.StatusNotFound, "no PlantUML block"}
	}
	if !query.Has("line") {
		return diagrams[0].Source, entry, nil
	}
	line, err := strconv.Atoi(query.Get("line"))
	if err != nil || line < 1 {
		return nil, FileEntry{}, &sourceError{http.StatusBadRequest, "invalid diagram line"}
	}
	for _, diagram := range diagrams {
		if diagram.Line == line {
			return diagram.Source, entry, nil
		}
	}
	return nil, FileEntry{}, &sourceError{http.StatusNotFound, "PlantUML block not found"}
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

	// Initial hello so the client can flag the connection as open.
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
			// Asset-like requests (anything with an extension) must 404
			// instead of falling through to the SPA's index.html — otherwise
			// the browser would parse HTML as JS / SVG / image and produce
			// confusing failures downstream.
			if filepath.Ext(path) != "" {
				http.NotFound(w, r)
				return
			}
		}
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})
}
