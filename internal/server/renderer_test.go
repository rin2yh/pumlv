package server

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderer_Render(t *testing.T) {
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
		if !strings.Contains(string(svg), ">next<") {
			t.Error("the line after the invalid bytes is lost")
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
