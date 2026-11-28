# Krewire Agent — Architecture & Subsystem Design

This document details the architectural boundaries, internal subsystem topology, and structural invariants of `github.com/krewire/agent`.

## Subsystem Architecture

The repository is organized into three modules coordinated by `go.work`:

```text
                     github.com/krewire/krew (CLI Toolchain)
                                   │
                                   ▼
                   github.com/krewire/agent/core
    ┌─────────────────────────────────────────────────────────────┐
    │  • Agent & Subagent Orchestrator (core/agent)               │
    │  • Cognitive Assistant & Control Plane (core/assistant)     │
    │  • Multi-Provider LLM Engine (core/providers)               │
    │  • Memory, Token Budget & Compaction (core/memory)          │
    │  • Sandboxed Tooling Engine & AST (core/tools)              │
    │  • SDLC Verification & Workflow Runtime (core/sdlc)         │
    │  • MCP & Transport Infrastructure (core/transport)          │
    └─────────────────────────────────────────────────────────────┘
                                   │
                    ┌──────────────┴──────────────┐
                    ▼                             ▼
   github.com/krewire/agent/conformance  github.com/krewire/agent/version
   (Automated Pure-Go Gates)             (SemVer Ecosystem Invariants)
                    │                             │
                    └──────────────┬──────────────┘
                                   ▼
                    github.com/krewire/krewire/*
                    (model, errs, sec, auth, version)
```

## Architectural Invariants

1. **Downwards Dependency Flow**:
   - `core` depends only on foundational packages (`github.com/krewire/krewire/model`, `errs`, `sec`, `auth`, `version`) and standard library primitives.
   - Core domain modules (`krewire/*`) never import `agent`.
   - Tooling CLI (`krew`) consumes `agent/core` to expose commands (`krew chat`, `krew agent`, `krew daemon`).
2. **Third-Party Isolation**:
   - HTTP communications to LLM APIs (OpenAI, Anthropic, Gemini, Ollama) and MCP transport use Go standard library `net/http` and `io` abstractions.
   - Zero external CGO or native C dependencies.
3. **Deterministic Fault Tolerance**:
   - Built-in multi-provider failover chains gracefully reroute prompt executions when upstream providers experience rate limits or network degradation.
4. **Docs-as-Code (DaC)**:
   - The `docs/` module is versioned, validated, and tested alongside the codebase with zero tolerance for broken links.
