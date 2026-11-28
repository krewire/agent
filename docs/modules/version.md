# Version Module (`agent/version`)

The `version` module (`github.com/krewire/agent/version`) declares the semantic version of the autonomous agent engine and specifies minimum compatible versions for upstream foundational modules.

## Ecosystem Contracts

The version package exposes:
- `Version`: The parsed semantic version of the agent module.
- `EcosystemRequires`: A dependency map enforcing minimum version compatibility with `github.com/krewire/krewire`.
- `VersionString()`: Formatted version string for CLI and runtime reporting.
