# Contributing to Krewire Agent

Guidelines for contributing to **Krewire Agent** (`github.com/krewire/agent`).

> All code, comments, docstrings, commit messages, and documentation must be written strictly in **English**.

## Invariants

1. **Pure Go (`CGO_ENABLED=0`)**: Completely CGO-free, enabling frictionless static compilation across Linux, macOS, and Windows.
2. **Third-Party Isolation Guard**: LLM provider drivers, MCP transports, and execution sandboxes avoid external C/native bindings.
3. **Strict Downward Layering**: `agent` builds upon foundational libraries (`github.com/krewire/krewire/*`) and exposes clean programmatic primitives. CLI drivers (`krew chat`, `krew agent`) are hosted in `krew`.
4. **Docs-as-Code (DaC)**: Any modifications to public APIs, provider options, or governance policies must include atomic documentation updates with 0 broken links.

## Quality Gates

Before opening a pull request, verify all 4 quality gates pass:

```bash
# 1. Formatting (must return 0 lines)
gofmt -l .

# 2. Static analysis
go vet ./...

# 3. Unit and layering tests
go test -v ./...

# 4. Pure Go static compilation
CGO_ENABLED=0 go build ./...
```
