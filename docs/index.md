# Krewire Agent — Developer & Contributor Documentation

Welcome to the internal engineering documentation for **`krewire/agent`** (`github.com/krewire/agent`), the autonomous AI agent engine, multi-provider LLM integration runtime, and SDLC governance platform for the Krewire digital ecosystem.

## Documentation Index

- [Architecture & Design](architecture.md): Cognitive loops, multi-provider drivers, tool execution sandboxes, memory management, and layering rules.
- [Getting Started](getting-started.md): Installation, initializing agents, configuring LLM providers, tool registration, and running ReAct loops.
- [Module Catalog](modules/index.md): Reference documentation for [`core`](modules/core.md), [`conformance`](modules/conformance.md), and [`version`](modules/version.md).
- [Contributing Guide](../CONTRIBUTING.md): Pure-Go invariants, quality gates, and automated test pipelines.

## Overview & Core Principles

- **Autonomous Agentic Loops**: ReAct cognitive loop implementation with role-based access control (RBAC), recursive subagent delegation, and structured streaming.
- **Multi-Provider LLM Integration**: Pure-Go unified drivers for OpenAI, Anthropic Claude, Google Gemini, Ollama (local), and deterministic mock providers for testing.
- **Context & Memory Management**: Token budget estimation, sliding-window context compression, deterministic session export/import, and compaction.
- **Deterministic Tool Calling**: Sandboxed AST exploration, unified diff patching, secure workspace file navigation, and safe command execution.
- **SDLC Governance Runtime**: Automated policy verification, architectural constraint enforcement, diff auditing, and autonomous pull request workflows.
- **Protocol Independence**: Standard Model Context Protocol (MCP) server/client implementation and HTTP/SSE streaming transports.
- **Pure Go (`CGO_ENABLED=0`)**: 100% CGO-free, single static binary compatibility with sub-millisecond cold starts.
