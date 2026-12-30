package server

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"github.com/rin2yh/pumlv/internal/fileformat"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var startTagPattern = regexp.MustCompile(`^@start([a-z]+)`)

var diagramTypes = []string{
	"uml", "bpm", "board", "chart", "chen", "chronology", "creole", "def", "ditaa", "dot",
	"ebnf", "files", "flow", "gantt", "git", "hcl", "jcckit", "json", "latex", "math",
	"mindmap", "nwdiag", "project", "regex", "salt", "wbs", "wire", "yaml",
}

type MarkdownDiagram struct {
	Line   int    `json:"line"`
	Title  string `json:"title,omitempty"`
	Source []byte `json:"-"`
}

func extractMarkdownPlantUML(data []byte) [][]byte {
	var sources [][]byte
	for _, diagram := range extractMarkdownDiagrams(data) {
		sources = append(sources, diagram.Source)
	}
	return sources
}

func extractMarkdownDiagrams(data []byte) []MarkdownDiagram {
	document := goldmark.DefaultParser().Parse(text.NewReader(data))
	var diagrams []MarkdownDiagram
	line, scanned := 1, 0
	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		block, ok := node.(*ast.FencedCodeBlock)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		if !fileformat.IsPlantUMLLanguage(string(block.Language(data))) {
			return ast.WalkContinue, nil
		}

		source := wrapDiagramSource(strings.TrimSpace(strings.ReplaceAll(string(block.Lines().Value(data)), "\r\n", "\n")))
		start := block.Info.Segment.Start
		line += bytes.Count(data[scanned:start], []byte("\n"))
		scanned = start
		diagrams = append(diagrams, MarkdownDiagram{Line: line, Title: extractDiagramTitle(source), Source: []byte(source + "\n")})
		return ast.WalkContinue, nil
	})
	return diagrams
}

func wrapDiagramSource(source string) string {
	lines := strings.Split(source, "\n")
	diagramType := "uml"
	if match := startTagPattern.FindStringSubmatch(strings.TrimSpace(lines[0])); match != nil && slices.Contains(diagramTypes, match[1]) {
		diagramType = match[1]
	} else {
		source = "@startuml\n" + source
	}
	if strings.TrimSpace(lines[len(lines)-1]) != "@end"+diagramType {
		source += "\n@end" + diagramType
	}
	return source
}

func extractDiagramTitle(source string) string {
	var title string
	for line := range strings.SplitSeq(source, "\n") {
		line = strings.TrimSpace(line)
		if line == "title" {
			return ""
		}
		if strings.HasPrefix(line, "title ") || strings.HasPrefix(line, "title\t") || strings.HasPrefix(line, "title:") {
			title = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(line, "title")), ":"))
		}
	}
	return title
}
