package server

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"

	puml "github.com/rin2yh/go-plantuml-wasm2go"
)

type Renderer struct {
	slots chan struct{}
}

func NewRenderer() *Renderer {
	return &Renderer{slots: make(chan struct{}, runtime.GOMAXPROCS(0))}
}

type Diagram struct {
	Source string
	Root   string
	Dir    string
}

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
	return engine.Render(strings.ToValidUTF8(d.Source, "\uFFFD"))
}
