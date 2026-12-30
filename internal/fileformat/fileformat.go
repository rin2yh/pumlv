package fileformat

import (
	"path/filepath"
	"strings"
)

const MarkdownExtension = ".md"

var plantUMLExtensions = []string{".puml", ".plantuml", ".iuml", ".wsd"}

func PlantUMLExtensions() []string {
	return append([]string(nil), plantUMLExtensions...)
}

func IsPlantUMLLanguage(language string) bool {
	for _, ext := range plantUMLExtensions {
		if strings.TrimPrefix(ext, ".") == language {
			return true
		}
	}
	return false
}

func IsMarkdown(path string) bool {
	return strings.EqualFold(filepath.Ext(path), MarkdownExtension)
}
