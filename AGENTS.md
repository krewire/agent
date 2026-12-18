# AGENTS.md — Krewire Agent

Agent guide for AI coding agents working inside `github.com/krewire/agent`.

`krewire/agent` is a **Layer 5 Product** (*Business & Coding Assistant*) built on the **Krewire Framework** (`github.com/krewire/krewire`), consuming Layer 2 AI & MCP libraries (`go.krewire.com/ai/*`, `go.krewire.com/mcp/*`) and isolated SQLite ORM persistence (`go.krewire.com/data/orm`, `go.krewire.com/data/sqlite`).

## Architecture Rules

- **Product vs. Libraries Boundary**: Reusable AI primitives (`core`, `providers`, `agent`, `memory`, `persona`, `tools`, `mcp`) belong in `go/ai/*`, `go/mcp/*`, `ts/ai/*`, and `ts/mcp/*`. This repository owns the Layer 5 **Business & Coding Assistant** product (`cmd/agent`, `internal/`, `web/`).
- **Isolated Database**: Persist sessions and messages in `/data/agent.db` via `go.krewire.com/data/orm` and `go.krewire.com/data/sqlite` (never share databases with other products).
- **Pure Go (`CGO_ENABLED=0`)**: All binaries and tests must compile without CGO.
- **Language**: Write all stored code, comments, docs, and commit messages strictly in English.

## Quality Gates

```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```
