# Conformance Module (`agent/conformance`)

The `conformance` module (`github.com/krewire/agent/conformance`) hosts automated architectural checks, boundary verification, and continuous integration quality gates.

## Automated Invariant Checks

- **Pure Go Verification**: Validates that all subpackages in `core`, `conformance`, and `version` compile cleanly under `CGO_ENABLED=0` without any external native library dependencies.
- **Layering Discipline**: Ensures `agent` code only imports standard library packages and approved Layer 1 foundational packages from `github.com/krewire/krewire/*`.
