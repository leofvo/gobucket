# AGENT.md

## Purpose

This repository builds `gobucket`, a Go CLI for S3-compatible bucket listing, download, and content analysis.
It also supports wordlist-based key bruteforce discovery when directory listing is blocked.

Primary references:
- `specs/001-product-proposal.md`
- `specs/002-build-plan.md`
- `specs/003-cli-contract.md`
- `specs/004-implementation-architecture.md`
- `specs/005-testing-strategy.md`
- `specs/006-data-models.md`

## Repository Layout

- `main.go`: entrypoint.
- `cmd/`: Cobra command tree and flag wiring.
- `pkg/` or `internal/` (target architecture): business logic packages.
- `specs/`: functional and technical specifications.
- `docs/`: documentation site (Astro).

## How To Add a Feature

1. Update spec first:
   - CLI behavior/flags -> `specs/003-cli-contract.md`
   - architecture impact -> `specs/004-implementation-architecture.md`
   - test expectations -> `specs/005-testing-strategy.md`
2. Implement in layered packages (CLI -> service/pipeline -> output).
3. Add unit tests with mock data (`httptest`, local fixtures).
4. Update docs (`README.md` and `docs/` pages) if user-facing behavior changed.

## Engineering Principles

- Follow relevant Twelve-Factor principles for this CLI project where they make sense:
  - configuration via flags/env (not hardcoded constants)
  - strict separation of config from code
  - reproducible build/test flow
  - stateless process behavior per execution
  - clear logs/output to stdout/stderr
- Apply DRY: avoid duplicated parsing, validation, transport, and rendering logic.
- Prefer abstraction boundaries that increase reuse:
  - interfaces for transport/client, discovery, scanning, and output writers
  - composition over tight coupling between CLI and business logic
- Use design patterns pragmatically (not ceremonially), especially where they improve modularity:
  - strategy pattern for auth mode and scan mode
  - factory/builder for client/runtime initialization
  - pipeline/worker-pool pattern for concurrent processing
- Keep modules small, focused, and testable with mocks/fixtures.
- Do not abstract prematurely; introduce abstraction when at least two concrete uses exist or near-term reuse is clear.

## Code Validation Flow

Run locally before opening a PR:

```bash
gofmt -w .
go test ./...
```

Recommended extra checks:

```bash
go test ./... -race
go vet ./...
```

Rules:
- No external network required for tests.
- Keep output format changes backward-compatible unless spec says otherwise.
- Keep secrets out of logs and test fixtures.
- Run bruteforce features only on authorized targets.

## Testing Standards

- Unit tests only with mock data for v1.
- Validate:
  - output line format (`[FOUND] ...`)
  - JSON/JSONL schema consistency
  - match occurrence counts
  - exit code behavior (`0/1/2/3`)
- Store reusable fixtures under `testdata/`.

## Documentation & Reporting

When a feature is merged:
- Update `README.md` usage examples.
- Update docs pages under `docs/src/content/docs/en/`.
- Add a short changelog note in PR description:
  - user-visible change
  - spec files touched
  - tests added/updated
