# Agent Module Catalog

The `agent` repository is organized as a multi-module Go workspace (`agent/go.work`, with no root `go.mod`):

| Module | Import Path | Package Name | Focus |
|---|---|---|---|
| [`core`](./core.md) | `github.com/krewire/agent/core` | `core` | Autonomous agent runtime, multi-provider LLM integrations, memory management, tool execution sandboxes, SDLC governance, personas, and transports. |
| [`conformance`](./conformance.md) | `github.com/krewire/agent/conformance` | `conformance` | Architecture tests, static analysis quality gates, and pure-Go build invariants (`CGO_ENABLED=0`). |
| [`version`](./version.md) | `github.com/krewire/agent/version` | `version` | Semantic versioning definitions and cross-ecosystem minimum requirement contracts. |

## Subsystem Dependency Map

```text
github.com/krewire/agent/core
   ├── imports github.com/krewire/krewire/model
   ├── imports github.com/krewire/krewire/errs
   ├── imports github.com/krewire/krewire/sec
   └── imports github.com/krewire/krewire/auth

github.com/krewire/agent/conformance
   └── imports Go testing and exec primitives for CGO-free gates

github.com/krewire/agent/version
   └── imports github.com/krewire/krewire/version
```
