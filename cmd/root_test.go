package cmd

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"github.com/rin2yh/pumlv/internal/fileformat"
	"github.com/rin2yh/pumlv/version"
)

func Test_init(t *testing.T) {
	got, err := rootCmd.Flags().GetStringSlice("ext")
	if err != nil {
		t.Fatal(err)
	}
	want := fileformat.PlantUMLExtensions()
	want = append(want, fileformat.MarkdownExtension)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("--ext default = %v, want %v", got, want)
	}
}

// resetFlags undoes --help and --version, which cobra keeps between runs.
func resetFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{"help", "version"} {
		if f := rootCmd.Flags().Lookup(name); f != nil {
			if err := f.Value.Set("false"); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// run executes the root command with args and returns what it wrote.
func run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	resetFlags(t)
	var out, errOut bytes.Buffer
	rootCmd.SetArgs(args)
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&errOut)
	err = Execute()
	return out.String(), errOut.String(), err
}

const wantHelp = `pumlv starts a local web server that previews PlantUML files in the browser with live reload.

Usage:
  pumlv [paths...] [flags]
  pumlv [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  credits     Print third-party license credits bundled in this binary
  help        Help about any command

Flags:
      --ext strings   File extensions to watch (default [.puml,.plantuml,.iuml,.wsd,.md])
  -h, --help          help for pumlv
      --host string   Host to bind (default "127.0.0.1")
      --no-open       Do not open the browser automatically
      --port int      TCP port to listen on (0 = pick a free port)
  -v, --version       version for pumlv

Use "pumlv [command] --help" for more information about a command.
`

func TestHelp(t *testing.T) {
	stdout, _, err := run(t, "--help")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != wantHelp {
		t.Errorf("--help printed:\n%s\nwant:\n%s", stdout, wantHelp)
	}
}

func TestRootCommandShort(t *testing.T) {
	if want := "Local PlantUML preview server"; rootCmd.Short != want {
		t.Errorf("Short = %q, want %q", rootCmd.Short, want)
	}
}

func TestVersion(t *testing.T) {
	stdout, _, err := run(t, "--version")
	if err != nil {
		t.Fatal(err)
	}
	if want := "pumlv version " + version.Version + " (" + version.Revision + ")\n"; stdout != want {
		t.Errorf("--version printed %q, want %q", stdout, want)
	}
}

func TestRootRequiresPath(t *testing.T) {
	if _, _, err := run(t); err == nil {
		t.Error("Execute without a path returned no error")
	}
}

func TestCredits(t *testing.T) {
	Credits = "bundled licenses\n"
	t.Cleanup(func() { Credits = "" })
	stdout, _, err := run(t, "credits")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != Credits {
		t.Errorf("credits printed %q, want %q", stdout, Credits)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestCreditsReturnsWriteError(t *testing.T) {
	Credits = "bundled licenses\n"
	t.Cleanup(func() { Credits = "" })
	want := errors.New("closed pipe")
	resetFlags(t)
	rootCmd.SetArgs([]string{"credits"})
	rootCmd.SetOut(failingWriter{want})
	rootCmd.SetErr(failingWriter{want})
	if err := Execute(); !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
}
