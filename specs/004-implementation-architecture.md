# Implementation Architecture (v1)

## 1) Layered Design

Proposed package layers:
- `internal/cli`: Cobra commands, flag binding, validation, exit-code mapping.
- `internal/config`: runtime config model and defaults.
- `internal/s3http`: raw HTTP S3-compatible client (list/get, signed/unsigned).
- `internal/listing`: pagination orchestration, delimiter folder mode, key filtering.
- `internal/discovery`: brute-force candidate generation and probe engine.
- `internal/search`: streaming scanners (text/regex/wordlist), gzip handling, occurrence counting.
- `internal/download`: concurrent object downloader and filesystem writer.
- `internal/output`: `found`, `json`, `jsonl` renderers.
- `internal/pipeline`: worker pools, rate limiting, shared orchestration.
- `internal/model`: DTO/domain structs for objects, matches, stats, errors.

## 2) Data Flow

1. CLI parses flags and builds `config.Runtime`.
2. Target parser resolves endpoint style and bucket context.
3. Listing pipeline retrieves keys/metadata (paged XML).
4. Optional mode branch:
   - list only -> output
   - bruteforce -> candidate generator -> probe workers -> output
   - download -> get objects -> write files -> output
   - search -> stream objects -> matcher -> output matches
5. Aggregator builds stats/errors and final exit code.

## 3) Concurrency Model

- Use goroutine worker pools for GET/download/search processing.
- Use dedicated probe worker pool for bruteforce requests.
- Listing stage feeds object jobs through bounded channels.
- Global request limiter (`rate-limit` + `burst`) wraps HTTP operations.
- Backpressure controlled by channel sizes and `--max-memory` budget.

## 4) Memory Model

- Global memory budget default: `250MB` via `--max-memory`.
- Per-object scan cap: `--max-bytes-per-object` (default `10MB`).
- Streaming first: avoid full-file buffering where possible.
- Reject/degrade work when budget guardrails are exceeded.

## 5) Auth + Transport

- Transport: `net/http` with tuned timeouts and keep-alive.
- Auth modes:
  - `none`: unsigned only
  - `sigv4`: always sign
  - `auto`: unsigned first, signed retry when applicable
- Custom request metadata:
  - `--user-agent`
  - repeated `--header`
  - optional insecure TLS (`--insecure`)

## 6) XML Compatibility Notes

- Parse standard list response fields from `specs/interface.md`:
  - `ListBucketResult`, `Contents`, `Key`, `Size`, `LastModified`, `ETag`, `IsTruncated`
- Folder-only mode uses `delimiter=/` and prefix fields from list response.
- Provider variance handled with tolerant parsing and clear error records.

## 7) Output Contracts by Layer

- `output/found`: strict line protocol
  - list: `[FOUND] <name> | <link>`
  - discovery: `[FOUND] <name> | <link>`
  - match: `[FOUND] <name> | <link> | <keyword_or_regex> | <occurrences>`
- `output/json` and `output/jsonl`: stable field names from `specs/003-cli-contract.md`.

## 8) Error and Exit Mapping

- Per-operation error objects include operation, key, status, reason.
- Fatal setup/validation errors -> exit `3` or `1`.
- Mixed success -> exit `2`.
- Success (including empty results) -> exit `0`.

## 9) Suggested Initial Milestone Split

1. CLI + config + validation
2. list engine + delimiter folder mode + found output
3. json/jsonl outputs + stats/errors
4. download worker pipeline
5. search pipeline (text/regex/wordlist + gzip + extensions)
6. auth mode integration and hardening
