# Krewire Agent

**Krewire Agent** (`github.com/krewire/agent`) is the Layer 5 **Business & Coding Assistant** product for the Krewire ecosystem, built on the **Krewire Framework** and powered by `go.krewire.com/ai/*`.

## Features

- **Dual-Mode Assistant**:
  - `hybrid` (`product-strategist`): PRDs, architecture specs, and delivery roadmaps
  - `business` (`business-analyst`): KPI modeling, SOPs, GTM planning, and executive memos
  - `coding` (`coding-assistant`): Go/TS engineering, refactoring, and review
- **Pluggable LLM Providers**: `openai`, `anthropic`, `gemini`, `ollama`, plus deterministic offline fallback when no API key is set.
- **Isolated ORM Persistence**: Stores conversation sessions and turns in `/data/agent.db` using `go.krewire.com/data/orm` and `go.krewire.com/data/sqlite`.
- **`.kiw` SSR Workspace**: Server-rendered UI at `/` alongside JSON APIs at `/api/agent/*`.

## Quick Start

```bash
cd agent
go run ./cmd/agent
```

Open `http://127.0.0.1:9010`.

## Quality Gates

```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```
