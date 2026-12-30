package server

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNewRenderer(t *testing.T) {
	want := runtime.GOMAXPROCS(0)
	if got := cap(NewRenderer().slots); got != want {
		t.Errorf("slots = %d, want %d", got, want)
	}
	if got := runtime.GOMAXPROCS(0); got != want {
		t.Errorf("GOMAXPROCS changed from %d to %d", want, got)
	}
}

func TestRenderer_Render(t *testing.T) {
	t.Run("never renders a canceled request that got a slot", func(t *testing.T) {
		r := &Renderer{slots: make(chan struct{}, 1)}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		for range 100 {
			if _, err := r.Render(ctx, Diagram{}); !errors.Is(err, context.Canceled) {
				t.Fatalf("err = %v, want context.Canceled", err)
			}
		}
	})
	t.Run("reports a folder it cannot use and frees the slot", func(t *testing.T) {
		root := t.TempDir()
		for _, tt := range []struct {
			name      string
			root, dir string
			want      string
		}{
			{"unrelated folders", "relative", root, "can't make"},
			{"missing root", filepath.Join(root, "gone"), filepath.Join(root, "gone"), "gone"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				r := NewRenderer()
				_, err := r.Render(context.Background(), Diagram{Source: "@startuml\n@enduml", Root: tt.root, Dir: tt.dir})
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Errorf("err = %v, want %q", err, tt.want)
				}
				if got := len(r.slots); got != 0 {
					t.Errorf("%d slots still taken", got)
				}
			})
		}
	})
	t.Run("skips a canceled request", func(t *testing.T) {
		r := &Renderer{slots: make(chan struct{}, 1)}
		r.slots <- struct{}{}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := r.Render(ctx, Diagram{Source: "@startuml\n@enduml"}); !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	})
	t.Run("keeps the lines of a source that is not UTF-8", func(t *testing.T) {
		root := t.TempDir()
		svg, err := NewRenderer().Render(context.Background(), Diagram{Source: "@startuml\nA -> B : \x82\xb1\x82\xf1\nA -> B : next\n@enduml\n", Root: root, Dir: root})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(svg), ">\uFFFD<") || !strings.Contains(string(svg), ">next<") {
			t.Errorf("want the replaced label and the line after it in %s", svg)
		}
	})
	t.Run("includes only files below root", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "docs")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "common.puml"), []byte("participant Shared\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(filepath.Dir(root), "outside.puml")

		tests := map[string]struct {
			include string
			want    string
		}{
			"parent folder in root": {"../common.puml", ">Shared<"},
			"outside root":          {outside, "cannot include"},
			"missing":               {"missing.puml", "cannot include"},
		}
		for name, tt := range tests {
			t.Run(name, func(t *testing.T) {
				source := "@startuml\n!include " + filepath.ToSlash(tt.include) + "\nAlice -> Bob\n@enduml"
				svg, err := NewRenderer().Render(context.Background(), Diagram{Source: source, Root: root, Dir: dir})
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(svg), tt.want) {
					t.Errorf("SVG does not contain %q", tt.want)
				}
			})
		}
	})
}
