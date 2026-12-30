package cmd

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"syscall"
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

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	resetFlags(t)
	var out bytes.Buffer
	rootCmd.SetArgs(args)
	rootCmd.SetOut(&out)
	rootCmd.SetErr(io.Discard)
	err := Execute()
	return out.String(), err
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

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

type serveResult struct {
	err    error
	stderr string
	files  int
}

func installFakeBrowser(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	opened := filepath.Join(t.TempDir(), "opened")
	script := "#!/bin/sh\nprintf %s \"$1\" > '" + opened + "'\n"
	for _, name := range []string{"xdg-open", "open"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	return opened
}

func writeDiagramDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.puml"), []byte("@startuml\n@enduml\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func serve(t *testing.T, args []string, whileUp func(addr string)) serveResult {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("a process cannot send itself SIGTERM on Windows")
	}
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	stderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	defer func() { os.Stderr = stderr }()

	var res serveResult
	var out strings.Builder
	read := make(chan struct{})
	go func() {
		defer close(read)
		lines := bufio.NewReader(r)
		for {
			line, err := lines.ReadString('\n')
			out.WriteString(line)
			if _, addr, ok := strings.Cut(line, "http://"); ok && strings.Contains(line, "listening on") {
				addr = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(addr), "\x1b[0m"))
				if resp, err := http.Get("http://" + addr + "/api/files"); err == nil {
					res.files = resp.StatusCode
					_ = resp.Body.Close()
				}
				if whileUp != nil {
					whileUp(addr)
				}
				_ = self.Signal(syscall.SIGTERM)
			}
			if err != nil {
				return
			}
		}
	}()

	resetFlags(t)
	rootCmd.SetArgs(args)
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	res.err = Execute()
	_ = w.Close()
	<-read
	res.stderr = out.String()
	return res
}

func TestExecute(t *testing.T) {
	t.Run("prints the help", func(t *testing.T) {
		stdout, err := run(t, "--help")
		if err != nil {
			t.Fatal(err)
		}
		if stdout != wantHelp {
			t.Errorf("--help printed:\n%s\nwant:\n%s", stdout, wantHelp)
		}
		if want := "Local PlantUML preview server"; rootCmd.Short != want {
			t.Errorf("Short = %q, want %q", rootCmd.Short, want)
		}
	})

	t.Run("prints the version", func(t *testing.T) {
		stdout, err := run(t, "--version")
		if err != nil {
			t.Fatal(err)
		}
		if want := "pumlv version " + version.Version + " (" + version.Revision + ")\n"; stdout != want {
			t.Errorf("--version printed %q, want %q", stdout, want)
		}
	})

	t.Run("requires a path", func(t *testing.T) {
		if _, err := run(t); err == nil {
			t.Error("Execute without a path returned no error")
		}
	})

	t.Run("prints the credits", func(t *testing.T) {
		Credits = "bundled licenses\n"
		t.Cleanup(func() { Credits = "" })
		stdout, err := run(t, "credits")
		if err != nil {
			t.Fatal(err)
		}
		if stdout != Credits {
			t.Errorf("credits printed %q, want %q", stdout, Credits)
		}
	})

	t.Run("returns the error of writing the credits", func(t *testing.T) {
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
	})

	t.Run("serves until SIGTERM and opens the browser", func(t *testing.T) {
		opened := installFakeBrowser(t)
		res := serve(t, []string{"--no-open=false", "--host", "127.0.0.1", "--port", "0", writeDiagramDir(t)}, nil)
		if res.err != nil {
			t.Fatalf("Execute: %v", res.err)
		}
		if res.files != http.StatusOK {
			t.Errorf("GET /api/files while serving: status %d, want 200", res.files)
		}
		url, err := os.ReadFile(opened)
		if err != nil {
			t.Fatalf("the browser was not started: %v", err)
		}
		port, ok := strings.CutPrefix(string(url), "http://127.0.0.1:")
		if _, err := strconv.Atoi(port); !ok || err != nil {
			t.Errorf("browser opened %q, want the address of the server", url)
		}
		want := "\x1b[;1mpumlv\x1b[0m listening on \x1b[;4m" + string(url) + "\x1b[0m\nshutting down...\n"
		if res.stderr != want {
			t.Errorf("stderr = %q, want %q", res.stderr, want)
		}
	})

	t.Run("starts no browser with --no-open", func(t *testing.T) {
		opened := installFakeBrowser(t)
		res := serve(t, []string{"--no-open", "--host", "127.0.0.1", "--port", "0", writeDiagramDir(t)}, nil)
		if res.err != nil {
			t.Fatalf("Execute: %v", res.err)
		}
		if url, err := os.ReadFile(opened); err == nil {
			t.Errorf("the browser was started with %q", url)
		}
		if strings.Contains(res.stderr, "browser") {
			t.Errorf("stderr mentions the browser: %q", res.stderr)
		}
	})

	t.Run("reports that the browser did not open", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		res := serve(t, []string{"--no-open=false", "--host", "127.0.0.1", "--port", "0", writeDiagramDir(t)}, nil)
		if res.err != nil {
			t.Fatalf("Execute: %v", res.err)
		}
		if res.files != http.StatusOK {
			t.Errorf("GET /api/files while serving: status %d, want 200", res.files)
		}
		_, rest, _ := strings.Cut(res.stderr, "\n")
		notice, rest, _ := strings.Cut(rest, "\n")
		if !strings.HasPrefix(notice, "failed to open browser: ") || len(notice) == len("failed to open browser: ") {
			t.Errorf("second line = %q, want why the browser did not open", notice)
		}
		if rest != "shutting down...\n" {
			t.Errorf("after the notice: %q, want the shutdown notice", rest)
		}
	})

	t.Run("fails before listening", func(t *testing.T) {
		busy, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = busy.Close() }()
		_, port, _ := net.SplitHostPort(busy.Addr().String())
		for _, tt := range []struct {
			name string
			port string
			path string
		}{
			{"missing path", "0", filepath.Join(t.TempDir(), "nope")},
			{"port in use", port, writeDiagramDir(t)},
		} {
			t.Run(tt.name, func(t *testing.T) {
				res := serve(t, []string{"--no-open", "--host", "127.0.0.1", "--port", tt.port, tt.path}, nil)
				if res.err == nil {
					t.Error("Execute returned no error")
				}
				if res.stderr != "" {
					t.Errorf("stderr = %q, want nothing", res.stderr)
				}
			})
		}
	})

	t.Run("returns the error of a shutdown that an idle connection holds up", func(t *testing.T) {
		var idle net.Conn
		defer func() {
			if idle != nil {
				_ = idle.Close()
			}
		}()
		res := serve(t, []string{"--no-open", "--host", "127.0.0.1", "--port", "0", writeDiagramDir(t)}, func(addr string) {
			conn, err := net.Dial("tcp", addr)
			if err != nil {
				t.Errorf("dial %s: %v", addr, err)
				return
			}
			idle = conn
			if resp, err := http.Get("http://" + addr + "/api/files"); err == nil {
				_ = resp.Body.Close()
			}
		})
		if res.err == nil {
			t.Fatal("Execute returned no error although the server could not shut down")
		}
		if !strings.Contains(res.stderr, "shutting down...\n") {
			t.Errorf("stderr = %q, want the shutdown notice", res.stderr)
		}
	})
}
