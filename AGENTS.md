# AGENTS.md

This document provides project guidance for AI coding agents working with **pumlv**, a CLI tool that opens PlantUML files in a browser with live-reload.

## Project Overview

pumlv is a Go HTTP server with an embedded React SPA, compiled into a single binary. Rendering runs in the server via [go-plantuml-wasm2go](https://github.com/rin2yh/go-plantuml-wasm2go), PlantUML itself translated from Java to Go — no Java, no browser-side engine, no external server required.

Go module: `github.com/rin2yh/pumlv`

## Key Requirements

- Go 1.25+
- Node.js 22+
- pnpm 9+

## Build & Development Commands

@Makefile

## Go linting

`make lint-backend` checks Go formatting and runs golangci-lint. The linter
version is pinned in `.golangci-lint-version`; CI installs that version before
running the same Make target.

The configuration enables `errcheck`, `govet`, `ineffassign`, `staticcheck`,
and `unused` for error handling and static analysis, plus `gocritic` for common
implementation improvements. `revive` checks argument counts (at most three),
error naming, receiver naming, and Go initialism casing such as `ID` and `HTTP`.

No standard rule can reliably determine whether an arbitrary function name
starts with a verb or whether a boolean predicate should start with `Is`. Those
conventions remain part of code review; this project does not add a custom
analyzer. When a function needs more than three arguments, group related values
into an options or request struct when that makes the call clearer.

## Architecture

**Backend (Go):**

- `cmd/root.go` — CLI entry point (Cobra)
- `internal/server/server.go` — net.Listen → http.Server, started under donegroup
- `internal/server/handlers.go` — `/api/files`, `/api/file`, `/api/render`, `/api/events`, SPA serving
- `internal/server/renderer.go` — SVG generation via go-plantuml-wasm2go; one engine per diagram, a few at a time
- `internal/server/files.go` — file enumeration and whitelist (Registry); prevents directory traversal
- `internal/server/watcher.go` — fsnotify + 100ms debounce → broadcast to Hub
- `internal/server/hub.go` — SSE pub/sub

**Frontend (Vite + React 19 + Tailwind v4):**

- `internal/frontend/src/plantuml/renderer.ts` — fetches the SVG of the selected diagram from `/api/render`
- `internal/frontend/scripts/generate-frontend-credits.mjs` — generates `credits/frontend.txt` from the SPA's production npm dependencies
- `internal/static/embed.go` — `//go:embed all:dist` bundles the frontend into the binary

## HTTP API

Internal endpoints (browser ↔ server). `/api/file` and `/api/render` enforce a whitelist to prevent directory traversal.

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/api/files` | List watched files (`[{path, rel, name, source}]`) |
| GET | `/api/file?path=...` | File source (text/plain) |
| GET | `/api/render?path=...` | Rendered diagram (image/svg+xml); `line` selects a Markdown block as in `/api/file` |
| GET | `/api/events` | SSE stream (`hello` / `changed` / `tree` events) |

## CI/CD

Uses **octocov** for coverage reporting. Releases automated via **tagpr** and **goreleaser**. `credits/` holds the bundled third-party license texts: `go.txt` and `frontend.txt` are generated. `go.txt` includes the NOTICE of go-plantuml-wasm2go, which covers the PlantUML engine.

## Architecture Decision Records

Store ADRs in `docs/adr/`. Record important future design decisions there using a concise Context / Decision / Consequences structure.

## Pull Requests

Verify every Test plan item yourself before handing the PR off — that includes UI behavior. Use `make test-frontend` / `make test-backend` / `make lint` for unit/lint checks, and the Playwright e2e suite (`make e2e`) or `make screenshot` for browser-level verification. If a feature lacks coverage, add an e2e test that exercises it. Pre-check every Test plan item you've verified; only leave something unchecked when verification is genuinely impossible in this environment, and call that out explicitly. Do not make the user point this out.

## Git

**Always ask for user confirmation before force-pushing** (`git push --force`, `git push --force-with-lease`, or any equivalent), regardless of branch. When integrating upstream changes into a feature branch, prefer `git merge` over `git rebase` so a normal push works and force-push is unnecessary in the first place.
