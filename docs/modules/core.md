# Core Module (`agent/core`)

The `core` module (`github.com/krewire/agent/core`) provides the foundational autonomous agent engine, multi-provider LLM drivers, and SDLC governance runtime for the Krewire ecosystem.

## Key Subpackages

- **`agent`**: Autonomous execution loop implementing ReAct patterns, RBAC privilege checks, event emitting, and recursive subagent delegation.
- **`assistant`**: High-level conversational assistant lifecycle with safety guardrails and multi-session control plane.
- **`providers`**: Unified LLM client drivers for OpenAI, Anthropic Claude, Google Gemini, Ollama, and test mocks with automated failover support.
- **`memory`**: Token budget calculation, sliding-window message history, session export/import, and compaction algorithms.
- **`tools`**: Deterministic tool calling primitives including Go AST manipulation, unified diff patching, safe workspace filesystem operations, and subagent orchestration.
- **`sdlc`**: SDLC policy verification, diff auditing, pull request generation, and architectural constraint enforcement.
- **`boost` & `persona`**: Declarative agent constitutions, persona definitions, and domain-specialized prompt templates.
- **`transport`**: Model Context Protocol (MCP) server/client implementation and HTTP/SSE streaming adapters.
