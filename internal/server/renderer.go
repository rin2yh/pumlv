package server

import (
	"context"
	"path/filepath"
	"runtime"

	puml "github.com/rin2yh/go-plantuml-wasm2go"
)

// Renderer turns PlantUML source into SVG. Every diagram runs in an engine of
// its own, so diagrams are rendered concurrently, a few at a time: one engine
// takes about 100 MB.
type Renderer struct {
	slots chan struct{}
}

// NewRenderer returns a renderer that draws as many diagrams at a time as
// there are CPUs.
func NewRenderer() *Renderer {
	return &Renderer{slots: make(chan struct{}, runtime.GOMAXPROCS(0))}
}

// A Diagram is PlantUML source and the files it can include: those below
// Root. Its relative paths start from the folder Dir.
type Diagram struct {
	Source string
	Root   string
	Dir    string
}

// Render returns the SVG of d. A request that is canceled while it waits for
// its turn is not rendered.
func (r *Renderer) Render(ctx context.Context, d Diagram) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r.slots <- struct{}{}:
	}
	defer func() { <-r.slots }()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(d.Root, d.Dir)
	if err != nil {
		return nil, err
	}
	engine, err := puml.New(puml.WithFiles(d.Root, filepath.ToSlash(rel)))
	if err != nil {
		return nil, err
	}
	return engine.Render(d.Source)
}
