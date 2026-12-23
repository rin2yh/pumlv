package server

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/rin2yh/pumlv/internal/fileformat"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// startTagPattern captures the diagram type of a start tag such as @startmindmap.
var startTagPattern = regexp.MustCompile(`^@start([a-z]+)`)

// diagramTypes lists the @start directives PlantUML defines. A first line that
// merely begins with "@start", such as a participant named @startup, is source.
var diagramTypes = map[string]struct{}{
	"uml": {}, "bpm": {}, "board": {}, "chart": {}, "chen": {}, "chronology": {}, "creole": {},
	"def": {}, "ditaa": {}, "dot": {}, "ebnf": {}, "files": {}, "flow": {}, "gantt": {}, "git": {},
	"hcl": {}, "jcckit": {}, "json": {}, "latex": {}, "math": {}, "mindmap": {}, "nwdiag": {},
	"project": {}, "regex": {}, "salt": {}, "wbs": {}, "wire": {}, "yaml": {},
}

// MarkdownDiagram identifies one fenced diagram by its opening fence line.
type MarkdownDiagram struct {
	Line   int    `json:"line"`
	Title  string `json:"title,omitempty"`
	Source []byte `json:"-"`
}

// extractMarkdownPlantUML extracts normalized sources in document order.
func extractMarkdownPlantUML(data []byte) [][]byte {
	var sources [][]byte
	for _, diagram := range extractMarkdownDiagrams(data) {
		sources = append(sources, diagram.Source)
	}
	return sources
}

// extractMarkdownDiagrams uses goldmark for Markdown syntax and normalizes PlantUML.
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
		// Fenced blocks are visited in document order, including inside lists
		// and blockquotes. Count each byte at most once, even across skipped blocks.
		start := block.Info.Segment.Start
		line += bytes.Count(data[scanned:start], []byte("\n"))
		scanned = start
		diagrams = append(diagrams, MarkdownDiagram{Line: line, Title: extractDiagramTitle(source), Source: []byte(source + "\n")})
		return ast.WalkContinue, nil
	})
	return diagrams
}

func isDiagramType(name string) bool {
	_, ok := diagramTypes[name]
	return ok
}

// wrapDiagramSource adds whichever boundary tag is missing. A block that opens
// with its own start tag (for example @startmindmap) keeps that diagram type
// instead of being nested inside @startuml; any other block is treated as UML.
func wrapDiagramSource(source string) string {
	lines := strings.Split(source, "\n")
	diagramType := "uml"
	if match := startTagPattern.FindStringSubmatch(strings.TrimSpace(lines[0])); match != nil && isDiagramType(match[1]) {
		diagramType = match[1]
	} else {
		source = "@startuml\n" + source
	}
	if strings.TrimSpace(lines[len(lines)-1]) != "@end"+diagramType {
		source += "\n@end" + diagramType
	}
	return source
}

// extractDiagramTitle returns a single-line title for the compact tree label.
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
