# Build Plan - S3-Compatible Bucket Dumper/Analyzer

## Phase 0 - Specification Freeze
- Confirm v1 scope from `specs/001-product-proposal.md`.
- Resolve open questions (default URL visibility only).
- Define acceptance criteria for each feature.

Deliverable:
- Finalized spec and test matrix in `./specs/`.

## Phase 1 - CLI and Configuration Skeleton
- Establish command contract and flag validation in Cobra.
- Define runtime config struct (timeouts, goroutine concurrency, filters, output format, rate-limit, user-agent, auth config, gzip behavior, memory budget).
- Implement deterministic exit code mapping.

Deliverable:
- Runnable CLI skeleton with argument parsing and help UX.

## Phase 2 - Bucket Listing Engine
- Parse bucket URL into endpoint + bucket context.
- Implement S3-compatible XML list requests with pagination support using raw HTTP (`net/http`) only.
- Add auth strategy:
  - public/unsigned requests
  - optional SigV4 signed requests for private buckets
- Normalize object metadata into internal model.
- Add include/exclude filtering on keys.
- Add `--folder-only` support using `delimiter=/`.
- Add blocked-listing fallback path with explicit bruteforce mode.

Deliverable:
- Default command lists all objects reliably across paginated buckets.

## Phase 3 - Output Layer
- Implement default `[FOUND]` renderer (human mode).
- Include keyword/regex occurrence suffix when scanning mode is active.
- Implement JSON and JSONL emitters.
- Add summary stats and structured error aggregation.

Deliverable:
- Stable, script-friendly outputs with clear schema.

## Phase 4 - Download Workflow
- Create safe path mapping from object keys to local files.
- Implement goroutine worker-pool downloader with retries and backoff.
- Add overwrite/flatten behavior.
- Track download stats (success/failed/bytes).

Deliverable:
- `--download` mode for selective/all object retrieval.

## Phase 4.5 - Bruteforce Discovery Workflow
- Implement candidate-key producer from `--bf-wordlist`.
- Add optional extension expansion from `--bf-extensions`.
- Probe candidates with configurable method (`HEAD` default, `GET` optional).
- Classify hits by configured positive status codes.
- Emit discovered keys through standard `[FOUND]` and JSON/JSONL outputs.

Deliverable:
- `--bruteforce` mode for discovery when listing is blocked.

## Phase 5 - Streaming Search Workflow
- Build object stream reader (no local persistence).
- Implement plain-text and regex matching.
- Implement wordlist matching (`--wordlist`) with per-term hit tracking.
- Add binary detection and max-byte guardrails.
- Add extension override (`--extensions`) to force raw text matching.
- Add optional gzip decompression for matching (`--gzip`).
- Emit match records with context excerpts.

Deliverable:
- `--search` / `--regex` mode with reliable streaming analysis.

## Phase 6 - Hardening and Quality
- Unit tests only (no external network), using mock S3-compatible XML/data.
- `httptest`-backed tests for list/get/scan flows and error scenarios.
- Snapshot/assertion tests for output consistency (`found`, `json`, `jsonl`).
- Add fixtures for edge cases:
  - Empty bucket
  - Truncated pagination
  - 403/404 objects
  - Large objects/binary payloads
- Benchmark listing/search throughput.
- Verify rate-limiter and custom header/user-agent behavior.
- Verify auth modes (public + signed) and gzip scan path.
- Verify bruteforce behavior (blocked listing fallback, candidate probing, status-code mapping).

Deliverable:
- Confidence baseline for correctness + performance.

## Phase 7 - Packaging and Documentation
- Produce user docs with common workflows.
- Add examples for list/download/search automation.
- Define release artifact strategy (single binary per platform).

Deliverable:
- User-ready CLI docs and reproducible release path.

---

## Proposed CLI Reference (v1)

### Default list
`gobucket https://target-bucket.s3.amazonaws.com`

Expected line format:
`[FOUND] <name> | <link>`

### List with machine output
`gobucket --format json https://target-bucket.s3.amazonaws.com`

### Print links only
`gobucket --links-only https://target-bucket.s3.amazonaws.com`

### List folders only
`gobucket --folder-only https://target-bucket.s3.amazonaws.com`

Behavior:
- Uses list requests with `delimiter=/` and returns prefixes only.

### Download all listed objects
`gobucket --download ./dump https://target-bucket.s3.amazonaws.com`

### Search plain text without download
`gobucket --search "api_key" https://target-bucket.s3.amazonaws.com`

### Search using wordlist
`gobucket --wordlist ./ioc-terms.txt https://target-bucket.s3.amazonaws.com`

Expected match line format:
`[FOUND] <name> | <link> | <keyword> | <occurrences>`

### Search regex with object filters
`gobucket --regex "(?i)secret|token" --include "\\.(txt|json|env)$" --extensions ".scn,.cfg" --gzip https://target-bucket.s3.amazonaws.com`

### Authenticated bucket listing
`gobucket --auth-mode sigv4 --access-key "$AWS_ACCESS_KEY_ID" --secret-key "$AWS_SECRET_ACCESS_KEY" --region us-east-1 https://private-bucket.example.com`

### Bruteforce discovery when listing is blocked
`gobucket --bruteforce --bf-wordlist ./keys.txt --bf-extensions ".txt,.bak,.env" https://target-bucket.s3.amazonaws.com`

## Acceptance Criteria (v1)
- Running with only bucket URL lists objects and exits `0` on success.
- Pagination works; no duplicate/missing keys across pages.
- `--folder-only` returns prefixes only.
- `--folder-only` uses `delimiter=/` listing behavior.
- Default memory cap is `250MB`, override available via `--max-memory`.
- Default output format is `[FOUND] <name> | <link>`.
- `--bruteforce` discovers keys from candidate lists when list operations fail or are denied.
- Download mode preserves file integrity and reports failures.
- Search mode scans streamed content without writing files to disk.
- Wordlist matching reports matched term and object path.
- Search output includes keyword/regex and occurrence count for matched objects.
- Tool works on both public buckets and authenticated buckets.
- `--gzip` supports scanning compressed content.
- Rate-limit and user-agent flags are honored in outbound requests.
- JSON/JSONL outputs are stable and documented.
- Unit-test suite runs with `go test ./...` and does not require real buckets.
- Partial failures return exit code `2` with actionable error details.
