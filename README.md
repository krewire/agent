# Krewire Agent (`github.com/krewire/agent`)

Autonomous AI agent engine, multi-provider LLM integrations, and SDLC governance runtime for the Krewire digital SDLC ecosystem.

Part of the [Krewire](https://krewire.com) digital SDLC ecosystem.

## Overview

Krewire Agent provides pure-Go agentic building blocks:
- Autonomous runtime with subagent delegation and role-based access control (`core/agent`)
- Unified LLM provider drivers: OpenAI, Anthropic, Gemini, Ollama, and mock testing (`core/providers`)
- Context window management, token budgeting, and session persistence (`core/memory`)
- SDLC quality verification and governance workflows (`core/sdlc`)
- Tool calling primitives: AST exploration, patching, execution sandboxes, and file system navigation (`core/tools`)
- Agent persona system and prompt templates (`core/persona`, `core/boost`)
- Model Context Protocol (MCP) and HTTP/SSE transport drivers (`core/transport`)

## Module Layout

The repository operates as a **Pure Multi-Module Monorepo** comprising **3 independent Go modules** linked via `go.work`, with zero `go.mod` at the repository root:

```text
agent/
├── go.work       # Go workspace linking local modules and krewire/{auth,errs,model,sec,version}
├── core/         # Autonomous agent engine, providers, tools, memory, persona, sdlc, transport, cli
├── conformance/  # Pure-Go build and layering verification tests
└── version/      # Semantic versioning and ecosystem compatibility metadata
```

## Architecture & Invariants

- **Pure Go & CGO-Free**: Fully compilable with `CGO_ENABLED=0`.
- **Ecosystem Battery Integration**: CLI driver commands (`krew chat`, `krew agent`, `krew daemon`) are built and executed inside `github.com/krewire/krew`, consuming `github.com/krewire/agent/core`.
- **Multi-Module Monorepo**: Pure monorepo without a root `go.mod`, coordinated via `go.work`.

## Prerequisites

- [Go](https://go.dev/) 1.27.3 or higher

## Quality Gates

Before submitting changes:
```bash
gofmt -l .
go vet ./...
go test -v ./...
CGO_ENABLED=0 go build ./...
```

## License

MIT License © 2026 Krewire Contributors
