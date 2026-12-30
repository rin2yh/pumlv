package fileformat

import (
	"strings"
	"testing"
)

func TestPlantUMLExtensions(t *testing.T) {
	t.Run("matches Markdown languages", func(t *testing.T) {
		for _, ext := range PlantUMLExtensions() {
			language := strings.TrimPrefix(ext, ".")
			if !IsPlantUMLLanguage(language) {
				t.Errorf("extension %q has no matching Markdown language %q", ext, language)
			}
		}
	})
	t.Run("returns a copy", func(t *testing.T) {
		extensions := PlantUMLExtensions()
		extensions[0] = ".changed"
		if got := PlantUMLExtensions()[0]; got != ".puml" {
			t.Fatalf("extension list changed through returned slice: %q", got)
		}
	})
}

func TestIsPlantUMLLanguage(t *testing.T) {
	for _, tt := range []struct {
		language string
		want     bool
	}{
		{"puml", true},
		{"plantuml", true},
		{"iuml", true},
		{"wsd", true},
		{"PUML", false},
		{"PlantUML", false},
		{"zzz", false},
	} {
		t.Run(tt.language, func(t *testing.T) {
			if got := IsPlantUMLLanguage(tt.language); got != tt.want {
				t.Errorf("IsPlantUMLLanguage(%q) = %v, want %v", tt.language, got, tt.want)
			}
		})
	}
}

func TestIsMarkdown(t *testing.T) {
	for _, tt := range []struct {
		path string
		want bool
	}{
		{"diagram.md", true},
		{"diagram.MD", true},
		{"diagram.Md", true},
		{"diagram.markdown", false},
	} {
		t.Run(tt.path, func(t *testing.T) {
			if got := IsMarkdown(tt.path); got != tt.want {
				t.Errorf("IsMarkdown(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
