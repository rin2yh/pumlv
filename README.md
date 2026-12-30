# pumlv
![Downloads](https://img.shields.io/github/downloads/rin2yh/pumlv/total)

A Go-based local preview server for PlantUML. Just run `pumlv <path>` and the diagram opens in your browser, re-rendering automatically whenever you save the file. No Java, no Docker, no external server required.

- Renders inside the `pumlv` process with PlantUML itself, translated from Java to Go — your source never leaves your machine
- `!include` of local files, the standard library (`!include <C4/C4_Context>`) and themes work
- Live re-render over SSE the moment you save
- Standalone process — works regardless of which editor you use

## Installation

Download a pre-built binary from the [releases page](https://github.com/rin2yh/pumlv/releases).

Or with [mise](https://mise.jdx.dev/) ([GitHub backend](https://mise.jdx.dev/dev-tools/backends/github.html)):

```sh
mise use -g github:rin2yh/pumlv
```


## Usage

```sh
pumlv ./docs                      # watch a directory recursively
pumlv ./design/seq.puml           # a single file
pumlv ./docs ./design/seq.puml    # multiple arguments are allowed
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--port` | `0` (pick a free port) | TCP port |
| `--host` | `127.0.0.1` | Bind host |
| `--no-open` | `false` | Do not launch the browser automatically |
| `--ext` | `.puml,.plantuml,.iuml,.wsd,.md` | File extensions to watch |

Markdown files containing a fenced `puml`, `plantuml`, `iuml`, or `wsd` block are also previewed. Backtick and tilde fences (three or more characters) are supported, and `@startuml` / `@enduml` may be omitted. Other diagram types keep their own tags, such as `@startmindmap` / `@endmindmap`. Each matching block appears under its Markdown file in document order, labeled with its opening fence line (for example, `L12: Authentication` when it has a single-line `title`, or `L32` otherwise). Select a block to preview it individually. Edits, additions, and removals update the tree and preview automatically; Markdown files without a supported block are hidden.

On startup pumlv prints `pumlv listening on http://127.0.0.1:<port>` and opens the URL in your default browser. Press `Ctrl+C` for a graceful shutdown.

### Shell completion

Run `pumlv completion bash|zsh|fish|powershell` to generate a completion script.
For setup instructions, run `pumlv completion <shell> --help`.

## Background

Existing PlantUML preview options have a few rough edges:

- Most tools are editor plugins (VSCode / IntelliJ / Vim, etc.) that stop working the moment you switch editors. pumlv runs as a standalone process, independent of any editor.
- Local rendering typically requires installing Java and Graphviz, or running Docker as separate infrastructure. pumlv has no runtime dependencies beyond the binary itself.
- Web-based tools (e.g. plantuml.com) send your diagram source to an external server. pumlv renders inside its own process; your source never leaves your machine.
- Editor plugins can only preview the file currently open in that editor. pumlv accepts any file or directory path on the command line, regardless of what you have open.

pumlv aims to remove all of these pain points.

> This repository is inspired by [k1LoW/mo](https://github.com/k1LoW/mo) (a local preview server for Markdown).

## About PlantUML rendering

pumlv renders with [go-plantuml-wasm2go](https://github.com/rin2yh/go-plantuml-wasm2go): the MIT-licensed variant of PlantUML, translated from Java to Go and compiled into the binary. The server draws each diagram and sends the SVG to the browser. PlantUML source is never sent to any external service.

- A diagram can `!include` the files below the folder that pumlv watches. When pumlv was started with a single file, that is the folder of the file.
- `!include` of a URL does not work.
- Class diagrams and the like are laid out by Smetana, PlantUML's own port of Graphviz.
- Very large diagrams fail when the engine runs out of memory, for example a sequence diagram with 5,000 messages.

## License

MIT. See [LICENSE](./LICENSE).

The PlantUML engine is third-party: PlantUML is MIT, and it contains Smetana (EPL-1.0), TeaVM (Apache-2.0) and others. Like PlantUML's own MIT variant, it embeds all themes and the whole standard library as data, some of which are under other terms: the theme `sunlust` and the library AdaML are GPL, the icons of the libraries awslib and ibm are CC BY-ND 2.0, and some libraries state no license.

Third-party license texts are bundled in [`credits/`](./credits): `go.txt` for the Go dependencies, which includes the notices of the PlantUML engine, and `frontend.txt` for the npm packages in the SPA bundle (both generated). Run `pumlv credits` to print them all.
