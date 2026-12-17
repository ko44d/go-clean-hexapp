# CLAUDE.md

Go template repository implementing Hexagonal Architecture. Before adding or modifying any feature, read `docs/DESIGN.md` to understand the architecture constraints.

## Commands

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/<layer>/<package>/...

# Regenerate all mocks (after changing interfaces)
go generate ./...

# Build the binary
go build -o go-clean-hexapp ./cmd/server

# Run locally with Docker Compose (includes PostgreSQL)
docker-compose up
```

## Definition of Done

Before marking any work complete:
- `go test ./...` passes
- `go build -o go-clean-hexapp ./cmd/server` succeeds
- Commits are made in meaningful units

## Architecture (summary)

Dependency direction: `handler → usecase → domain ← repository`

- Domain layer owns repository interfaces — not the infrastructure layer
- Handlers depend on interfaces they define themselves — never on concrete usecase structs
- No ORM. Raw SQL via `pgx` only.

For full architecture diagram, layer responsibilities, and API spec → `docs/DESIGN.md`

## Coding Style

Follow [Effective Go](https://go.dev/doc/effective_go). Key rules enforced in this project:

- Constructors are named `New()`, not `NewFoo()` — the package name provides the context
- Receiver names are abbreviated from the type (`t` for `*Task`); never `this` or `self`
- Errors are sentinel values (`var ErrFoo = errors.New("...")`); compare them with `errors.Is`, never with `==` or by error string
- Wrap errors with `fmt.Errorf("context: %w", err)` so the failure site is always traceable
- Interfaces belong in the consuming package, not the implementing package. Exception: repository interfaces are owned by the domain (see `docs/DESIGN.md`)
- Package names are singular and lowercase (`task`, not `tasks`). Exception: generated mock packages are named `mocks` (mockgen convention)

## Testing Pattern

Tests use **Ginkgo v2 + Gomega** (BDD style). Mocks are generated with `go tool mockgen` (pinned in `go.mod`; no separate install needed).

- Run `go generate ./...` whenever an interface changes
- Mocks live in a `mocks/` subpackage next to the interface they mock (current locations: `docs/DESIGN.md`)
- Unit tests use mocks; no integration tests against a real database
- Never call non-deterministic sources (current time, UUID generation, random numbers) directly in domain or usecase code. Inject them through small interfaces (e.g. a clock, an ID generator) and fix their values with mocks in tests, so tests assert exact values instead of "something was set"
