# AGENTS.md — Krewire Agent

Operational guide and behavioral rules for autonomous AI agents working inside `krewire/agent`.

## Architecture & Boundaries

- Pure Multi-Module Monorepo with constituent modules in `core/`, `conformance/`, `version/`.
- Zero root `go.mod`; workspace orchestrated through native `go.work` (also links `../krewire/{auth,errs,model,sec,version}`).
- Layer 2 library: strictly pure-Go standard library first (`CGO_ENABLED=0`), downward-only dependencies.
- No CLI binaries are built here; all developer CLI entrypoints live in `github.com/krewire/krew`.

## Language Standards

- Write all stored artifacts (code, comments, docstrings, docs, and commit messages) strictly in English.
- If the human writes in Indonesian or another language, reply in their language in chat while keeping stored artifacts in English.

## Quality Gates

Before completing changes:
```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```
