package server

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func Test_extractMarkdownPlantUML(t *testing.T) {
	t.Run("golden files", func(t *testing.T) {
		for _, tt := range []struct{ name, input, want string }{
			{"puml with backticks adds both tags", "puml-backticks-no-tags.md", "sequence.puml"},
			{"puml with backticks adds the end tag", "puml-backticks-start-only.md", "sequence.puml"},
			{"puml with backticks adds the start tag", "puml-backticks-end-only.md", "sequence.puml"},
			{"puml with backticks preserves both tags", "puml-backticks-both-tags.md", "sequence.puml"},
			{"puml with tildes adds both tags", "puml-tildes-no-tags.md", "sequence.puml"},
			{"puml with tildes adds the end tag", "puml-tildes-start-only.md", "sequence.puml"},
			{"puml with tildes adds the start tag", "puml-tildes-end-only.md", "sequence.puml"},
			{"puml with tildes preserves both tags", "puml-tildes-both-tags.md", "sequence.puml"},
			{"puml with long-backticks adds both tags", "puml-long-backticks-no-tags.md", "sequence.puml"},
			{"puml with long-backticks adds the end tag", "puml-long-backticks-start-only.md", "sequence.puml"},
			{"puml with long-backticks adds the start tag", "puml-long-backticks-end-only.md", "sequence.puml"},
			{"puml with long-backticks preserves both tags", "puml-long-backticks-both-tags.md", "sequence.puml"},
			{"plantuml with backticks adds both tags", "plantuml-backticks-no-tags.md", "sequence.puml"},
			{"plantuml with backticks adds the end tag", "plantuml-backticks-start-only.md", "sequence.puml"},
			{"plantuml with backticks adds the start tag", "plantuml-backticks-end-only.md", "sequence.puml"},
			{"plantuml with backticks preserves both tags", "plantuml-backticks-both-tags.md", "sequence.puml"},
			{"plantuml with tildes adds both tags", "plantuml-tildes-no-tags.md", "sequence.puml"},
			{"plantuml with tildes adds the end tag", "plantuml-tildes-start-only.md", "sequence.puml"},
			{"plantuml with tildes adds the start tag", "plantuml-tildes-end-only.md", "sequence.puml"},
			{"plantuml with tildes preserves both tags", "plantuml-tildes-both-tags.md", "sequence.puml"},
			{"plantuml with long-backticks adds both tags", "plantuml-long-backticks-no-tags.md", "sequence.puml"},
			{"plantuml with long-backticks adds the end tag", "plantuml-long-backticks-start-only.md", "sequence.puml"},
			{"plantuml with long-backticks adds the start tag", "plantuml-long-backticks-end-only.md", "sequence.puml"},
			{"plantuml with long-backticks preserves both tags", "plantuml-long-backticks-both-tags.md", "sequence.puml"},
			{"iuml with backticks adds both tags", "iuml-backticks-no-tags.md", "sequence.puml"},
			{"iuml with backticks adds the end tag", "iuml-backticks-start-only.md", "sequence.puml"},
			{"iuml with backticks adds the start tag", "iuml-backticks-end-only.md", "sequence.puml"},
			{"iuml with backticks preserves both tags", "iuml-backticks-both-tags.md", "sequence.puml"},
			{"iuml with tildes adds both tags", "iuml-tildes-no-tags.md", "sequence.puml"},
			{"iuml with tildes adds the end tag", "iuml-tildes-start-only.md", "sequence.puml"},
			{"iuml with tildes adds the start tag", "iuml-tildes-end-only.md", "sequence.puml"},
			{"iuml with tildes preserves both tags", "iuml-tildes-both-tags.md", "sequence.puml"},
			{"iuml with long-backticks adds both tags", "iuml-long-backticks-no-tags.md", "sequence.puml"},
			{"iuml with long-backticks adds the end tag", "iuml-long-backticks-start-only.md", "sequence.puml"},
			{"iuml with long-backticks adds the start tag", "iuml-long-backticks-end-only.md", "sequence.puml"},
			{"iuml with long-backticks preserves both tags", "iuml-long-backticks-both-tags.md", "sequence.puml"},
			{"wsd with backticks adds both tags", "wsd-backticks-no-tags.md", "sequence.puml"},
			{"wsd with backticks adds the end tag", "wsd-backticks-start-only.md", "sequence.puml"},
			{"wsd with backticks adds the start tag", "wsd-backticks-end-only.md", "sequence.puml"},
			{"wsd with backticks preserves both tags", "wsd-backticks-both-tags.md", "sequence.puml"},
			{"wsd with tildes adds both tags", "wsd-tildes-no-tags.md", "sequence.puml"},
			{"wsd with tildes adds the end tag", "wsd-tildes-start-only.md", "sequence.puml"},
			{"wsd with tildes adds the start tag", "wsd-tildes-end-only.md", "sequence.puml"},
			{"wsd with tildes preserves both tags", "wsd-tildes-both-tags.md", "sequence.puml"},
			{"wsd with long-backticks adds both tags", "wsd-long-backticks-no-tags.md", "sequence.puml"},
			{"wsd with long-backticks adds the end tag", "wsd-long-backticks-start-only.md", "sequence.puml"},
			{"wsd with long-backticks adds the start tag", "wsd-long-backticks-end-only.md", "sequence.puml"},
			{"wsd with long-backticks preserves both tags", "wsd-long-backticks-both-tags.md", "sequence.puml"},
			{"rejects prose without a code block", "no-block.md", "no-block.puml"},
			{"rejects an unsupported language", "other-language.md", "no-block.puml"},
			{"rejects a fence shorter than three characters", "short-fence.md", "no-block.puml"},
			{"ignores a PlantUML example inside another code block", "nested-example.md", "no-block.puml"},
			{"rejects backticks in a backtick fence info string", "backtick-in-info.md", "no-block.puml"},
			{"accepts indented fences and normalizes CRLF", "indented-crlf.md", "sequence.puml"},
			{"extracts a code block inside a blockquote", "blockquote.md", "sequence.puml"},
			{"extracts a code block inside a list item", "list-item.md", "sequence.puml"},
			{"ignores fences inside indented code", "indented-code.md", "no-block.puml"},
			{"non-UML diagram preserves both tags", "mindmap-both-tags.md", "mindmap.puml"},
			{"non-UML diagram adds the matching end tag", "mindmap-start-only.md", "mindmap.puml"},
			{"ignores fences inside an HTML comment", "html-comment.md", "no-block.puml"},
			{"accepts metadata after the language", "info-metadata.md", "sequence.puml"},
			{"wraps an empty supported block", "empty-block.md", "empty-block.puml"},
			{"extracts an unclosed fence through end of file", "unclosed-block.md", "sequence.puml"},
			{"selects the first supported block", "first-matching-block.md", "sequence.puml"},
			{"preserves a mismatched closing fence as source", "mismatched-fence.md", "mismatched-fence.puml"},
			{"preserves a short closing fence as source", "short-closing-fence.md", "short-closing-fence.puml"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				input, err := os.ReadFile(filepath.Join("testdata", "markdown", tt.input))
				if err != nil {
					t.Fatal(err)
				}
				want, err := os.ReadFile(filepath.Join("testdata", "markdown", tt.want))
				if err != nil {
					t.Fatal(err)
				}
				diagrams := extractMarkdownPlantUML(input)
				if wantFound := len(want) != 0; (len(diagrams) > 0) != wantFound {
					t.Fatalf("found = %v, want %v (%s)", len(diagrams) > 0, wantFound, tt.want)
				}
				if wantFound := len(want) != 0; wantFound && !bytes.Equal(diagrams[0], want) {
					t.Fatalf("PlantUML differs from %s\ngot:\n%s\nwant:\n%s", tt.want, diagrams[0], want)
				}
			})
		}
	})
	t.Run("language preserves case sensitivity", func(t *testing.T) {
		for _, tt := range []struct {
			language string
			want     bool
		}{
			{"puml", true},
			{"plantuml", true},
			{"iuml", true},
			{"wsd", true},
			{"PUML", false},
		} {
			t.Run(tt.language, func(t *testing.T) {
				input := []byte("```" + tt.language + "\nAlice -> Bob\n```")
				got := len(extractMarkdownPlantUML(input)) > 0
				if got != tt.want {
					t.Errorf("extractMarkdownPlantUML found = %v, want %v", got, tt.want)
				}
			})
		}
	})
	t.Run("preserves block order", func(t *testing.T) {
		input, err := os.ReadFile(filepath.Join("testdata", "markdown", "first-matching-block.md"))
		if err != nil {
			t.Fatal(err)
		}
		got := extractMarkdownPlantUML(input)
		if len(got) != 2 {
			t.Fatalf("extracted %d blocks, want 2", len(got))
		}
		for i, name := range []string{"sequence.puml", "sequence-reverse.puml"} {
			want, err := os.ReadFile(filepath.Join("testdata", "markdown", name))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got[i], want) {
				t.Errorf("block %d = %q, want %q from %s", i, got[i], want, name)
			}
		}
	})
	t.Run("treats a block without a start tag as UML", func(t *testing.T) {
		for _, tt := range []struct{ name, body, want string }{
			{"misspelled end tag", "A -> B\n@endum", "@startuml\nA -> B\n@endum\n@enduml\n"},
			{"second diagram of another type", "A -> B\n@enduml\n\n@startmindmap\n* Root\n@endmindmap", "@startuml\nA -> B\n@enduml\n\n@startmindmap\n* Root\n@endmindmap\n@enduml\n"},
			{"first line that only resembles a start tag", "@startup -> Server: boot", "@startuml\n@startup -> Server: boot\n@enduml\n"},
			{"end tag of another type", "* Root\n@endmindmap", "@startuml\n* Root\n@endmindmap\n@enduml\n"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				got := extractMarkdownPlantUML([]byte("```puml\n" + tt.body + "\n```\n"))
				if len(got) != 1 || string(got[0]) != tt.want {
					t.Fatalf("got %q, want %q", got, tt.want)
				}
			})
		}
	})
}

func Test_extractMarkdownDiagrams(t *testing.T) {
	t.Run("labels", func(t *testing.T) {
		for _, tt := range []struct {
			name, input string
			lines       []int
			titles      []string
		}{
			{"ordered titles", "# 図\n\n```plantuml\ntitle 認証フロー\nAlice -> Bob\n```\n\n~~~puml\nBob -> Alice\n~~~", []int{3, 8}, []string{"認証フロー", ""}},
			{"nested CRLF and empty", "> ```puml\r\n> title: Nested\r\n> Alice -> Bob\r\n> ```\r\n\r\n- ```puml\r\n  ```\r\n", []int{1, 6}, []string{"Nested", ""}},
			{"multiline", "```puml\ntitle\nLong\nend title\nAlice -> Bob\n```", []int{1}, []string{""}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				got := extractMarkdownDiagrams([]byte(tt.input))
				if len(got) != len(tt.lines) {
					t.Fatalf("got %d diagrams", len(got))
				}
				for i, d := range got {
					if d.Line != tt.lines[i] || d.Title != tt.titles[i] {
						t.Errorf("diagram %d: line=%d title=%q", i, d.Line, d.Title)
					}
				}
			})
		}
	})
	t.Run("incremental lines across mixed blocks", func(t *testing.T) {
		lines := []string{"# 図", "", "```text", "```puml", "title Hidden", "```", "", "> ~~~plantuml", "> title Quoted", "> Alice -> Bob", "> ~~~", "", "- ```puml", "  ```", "", "```javascript", "console.log('hi')", "```", "", "~~~iuml", "title", "Multiline", "end title", "Bob -> Alice", "~~~", "", "```wsd"}
		want := []MarkdownDiagram{{Line: 8, Title: "Quoted", Source: []byte("@startuml\ntitle Quoted\nAlice -> Bob\n@enduml\n")}, {Line: 13, Source: []byte("@startuml\n\n@enduml\n")}, {Line: 20, Source: []byte("@startuml\ntitle\nMultiline\nend title\nBob -> Alice\n@enduml\n")}, {Line: 27, Source: []byte("@startuml\n\n@enduml\n")}}
		for _, tt := range []struct{ name, newline string }{{"LF", "\n"}, {"CRLF", "\r\n"}} {
			t.Run(tt.name, func(t *testing.T) {
				got := extractMarkdownDiagrams([]byte(strings.Join(lines, tt.newline)))
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("diagrams = %#v, want %#v", got, want)
				}
			})
		}
	})
	t.Run("counts a leading blank line", func(t *testing.T) {
		diagrams := extractMarkdownDiagrams([]byte("\n```puml\nAlice -> Bob\n```\n"))
		if len(diagrams) != 1 || diagrams[0].Line != 2 {
			t.Errorf("diagrams = %+v, want one at line 2", diagrams)
		}
	})
}

func Test_wrapDiagramSource(t *testing.T) {
	types := []string{"uml", "bpm", "board", "chart", "chen", "chronology", "creole", "def", "ditaa", "dot", "ebnf", "files", "flow", "gantt", "git", "hcl", "jcckit", "json", "latex", "math", "mindmap", "nwdiag", "project", "regex", "salt", "wbs", "wire", "yaml"}
	for _, diagramType := range types {
		t.Run("keeps a "+diagramType+" diagram as written", func(t *testing.T) {
			source := "@start" + diagramType + "\nbody\n@end" + diagramType
			if got := wrapDiagramSource(source); got != source {
				t.Errorf("wrapDiagramSource(%q) = %q, want it unchanged", source, got)
			}
		})
	}
}

func Test_extractDiagramTitle(t *testing.T) {
	for _, tt := range []struct {
		name   string
		source string
		want   string
	}{
		{"space", "@startuml\ntitle Login\n@enduml", "Login"},
		{"tab", "@startuml\ntitle\tLogin\n@enduml", "Login"},
		{"colon", "@startuml\ntitle:Login\n@enduml", "Login"},
		{"indented", "@startuml\n  title Login\n@enduml", "Login"},
		{"blank line after the title", "@startuml\ntitle Login\n\nAlice -> Bob\n@enduml", "Login"},
		{"last title wins", "@startuml\ntitle Login\ntitle Logout\n@enduml", "Logout"},
		{"multi-line title after a title", "@startuml\ntitle Login\ntitle\nLogout\nend title\n@enduml", ""},
		{"indented multi-line title", "@startuml\ntitle Login\n  title\nLogout\nend title\n@enduml", ""},
		{"no title", "@startuml\ntitled Login\n@enduml", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractDiagramTitle(tt.source); got != tt.want {
				t.Errorf("extractDiagramTitle(%q) = %q, want %q", tt.source, got, tt.want)
			}
		})
	}
}

func benchmarkMarkdown(diagrams int) []byte {
	var source strings.Builder
	source.WriteString("# Benchmark diagrams\n\n")
	for i := 0; i < diagrams; i++ {
		fmt.Fprintf(&source, "## Diagram %05d\n\nText before the diagram.\n\n```plantuml\ntitle Diagram %05d\nAlice -> Bob: request\nBob --> Alice: response\n```\n\n", i, i)
	}
	return []byte(source.String())
}

func BenchmarkMarkdownDiagrams(b *testing.B) {
	for _, diagrams := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("diagrams=%d", diagrams), func(b *testing.B) {
			source := benchmarkMarkdown(diagrams)
			if got := len(extractMarkdownDiagrams(source)); got != diagrams {
				b.Fatalf("got %d diagrams, want %d", got, diagrams)
			}
			b.ReportAllocs()
			b.SetBytes(int64(len(source)))
			for b.Loop() {
				extractMarkdownDiagrams(source)
			}
		})
	}
}
