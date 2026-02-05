# Testing Strategy (v1)

## 1) Scope

- Unit tests only, with mock data and local mock servers.
- No dependency on real S3 buckets or external network.
- Command used for CI/local validation: `go test ./...`.

## 2) Test Types

- Parser tests:
  - URL parser
  - XML list parser (including `IsTruncated`, markers/tokens, `Contents`)
  - size/duration flag parsing (`--max-memory`, `--timeout`, etc.)
- Validation tests:
  - incompatible flags
  - regex compile failures
  - auth-mode credential requirements
- Output contract tests:
  - exact `[FOUND]` line format
  - keyword/occurrence suffix format
  - JSON/JSONL schema and field consistency
- Pipeline behavior tests:
  - concurrency determinism for totals/errors
  - rate-limit path
  - partial-failure exit code (`2`)
- Bruteforce discovery tests:
  - list blocked (`403`) + probe success for known keys
  - wordlist loading and extension expansion
  - `HEAD` vs `GET` probe behavior
  - status-code classification via `--bf-status-codes`
- Search tests:
  - text, regex, wordlist modes
  - extension-forced raw text path
  - gzip scan path
  - binary-skip behavior

## 3) Mocking Strategy

- Use `net/http/httptest` for S3-compatible endpoints.
- Keep XML fixtures in `testdata/fixtures/`:
  - empty bucket
  - folder prefixes
  - paginated responses
  - mixed status responses
  - listing blocked response
- Keep object payload fixtures:
  - plain text
  - gzip text
  - binary sample

## 4) Quality Gates

- `go test ./...` must pass before merge.
- New features require:
  - positive path test
  - failure/edge test
  - output contract assertion
- Any output format change requires spec update (`specs/003-cli-contract.md`) and test update.

## 5) Suggested Test Layout

- `internal/.../*_test.go` per package.
- `testdata/` for fixtures only.
- Avoid brittle timing assertions; prefer bounded eventual checks for concurrent code.

## 6) Coverage Focus (Risk-Based)

Prioritize:
1. XML parsing and pagination correctness.
2. Output formatting accuracy.
3. Search match counting consistency.
4. Bruteforce discovery correctness and false-positive control.
5. Exit code behavior under partial failures.
