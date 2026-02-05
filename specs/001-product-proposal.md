# S3-Compatible Bucket Dumper/Analyzer - Product Proposal

## 1) Purpose
Build a Go CLI tool that inspects an S3-compatible bucket endpoint from a bucket URL, then:
- Lists all discovered objects (default behavior).
- Lists folder/prefix entries only when requested.
- Supports key bruteforcing when listing is blocked.
- Prints direct object links.
- Downloads objects to a local folder.
- Searches object content (regex or plain text) **without saving files locally**.
- Works against both public and authenticated buckets.

Primary use case: fast reconnaissance and analysis of publicly accessible object storage.

## 2) Scope

### In Scope (v1)
- Accept bucket URL input (HTTP/HTTPS).
- List objects recursively using S3 List API XML responses.
- Parse S3-compatible XML shaped like `specs/interface.md`.
- Show key metadata (key, size, last modified, etag, URL).
- Download single/all matched objects into a user-specified folder.
- Stream object content and scan with:
  - Plain-text match
  - Regex match
  - Wordlist-based matching (multiple plain terms)
- Support pagination (`IsTruncated`, continuation token / marker handling).
- Brute-force key discovery mode (wordlist-driven) via direct object requests.
- Output in human-readable and JSON formats.
- Exit codes suitable for scripting.
- High-throughput concurrent processing via goroutines.
- Optional authenticated requests for private buckets.

### Out of Scope (v1)
- Write/delete objects.
- Deep file-type parsing (PDF extraction, archive unpacking, etc.).
- Distributed scanning across multiple hosts.

## 3) Assumptions
- Many targets will be public buckets or permissive object paths.
- Endpoint may be AWS S3 or S3-compatible providers.
- Some objects will be binary or very large; scanner must be safe by default.
- Implementation should use direct HTTP requests and XML parsing (no boto3, no AWS SDK dependency by default).

## 4) User Stories
- As a security analyst, I run one command with a bucket URL and immediately see all exposed keys.
- As a pentester, I export results to JSON for automation/pipelines.
- As an investigator, I download selected files for offline review.
- As a responder, I scan content for IOCs/secrets without persisting files to disk.

## 5) Proposed CLI UX

Binary name (proposal): `gobucket`

### Core command shape
`gobucket [global flags] <bucket-url> [mode flags]`

Default mode (no mode flags): list objects.

### Main flags
- `--format found|json|jsonl` (default: `found`)
- `--timeout 15s`
- `--concurrency 8`
- `--rate-limit 0` (requests/second; `0` = unlimited)
- `--burst 10` (token bucket burst size)
- `--max-objects N` (limit for safety/testing)
- `--max-memory 250MB` (global memory budget; customizable)
- `--include REGEX` (filter keys)
- `--exclude REGEX`
- `--insecure` (allow invalid TLS certs)
- `--user-agent "gobucket/<version>"`
- `--header "K: V"` (repeatable custom header)
- `--access-key <key>` (optional auth)
- `--secret-key <secret>` (optional auth)
- `--session-token <token>` (optional auth)
- `--region <region>` (default: `us-east-1`, used for signed auth)
- `--auth-mode auto|none|sigv4` (default: `auto`)
- `--bruteforce` (enable key bruteforce mode)
- `--bf-wordlist ./keys.txt` (candidate keys/prefixes, one per line)
- `--bf-extensions ".txt,.json,.env,.bak"` (optional suffix expansion)
- `--bf-method HEAD|GET` (default: `HEAD`)
- `--bf-status-codes "200,206,301,302,403"` (treat as found candidates)

### List behavior (default)
- `gobucket https://example-bucket.s3.amazonaws.com`

### Folder-only listing
- `--folder-only` (returns prefixes only, using `delimiter=/` list requests)

### Link-centric output
- `--links-only` (print object URL per line)

### Download mode
- `--download ./loot`
- `--flatten` (optional: remove directory structure)
- `--overwrite`

### Search mode (streaming, no local save)
- `--search "password="` (plain text)
- `--wordlist ./terms.txt` (one term per line)
- `--regex "(?i)aws(.{0,20})secret"`
- `--context 2` (optional lines before/after match)
- `--max-bytes-per-object 10MB` (scanner guardrail)
- `--text-only` (skip binary-like objects)
- `--extensions ".txt,.json,.env,.cfg,.scn"` (force-open matching extensions as raw text)
- `--gzip` (decompress gzip content for matching when applicable)

### Bruteforce mode
- `gobucket --bruteforce --bf-wordlist ./keys.txt https://example-bucket.s3.amazonaws.com`
- Intended for cases where bucket listing is denied but direct object paths may still resolve.

## 6) Expected Output/Response

### Default (`found`)
Per listed object:
- `[FOUND] <name> | <link>`

Per match hit (search/wordlist/regex):
- `[FOUND] <name> | <link> | <keyword_or_regex> | <occurrences>`

Notes:
- For plain `--search`, `<keyword_or_regex>` is the search text.
- For `--wordlist`, one line is emitted per matched keyword for that object.
- For `--regex`, `<keyword_or_regex>` is the regex pattern label.
- For bruteforce hits, `<name>` is the candidate key that resolved as present.

Footer summary:
- `objects_total`
- `bytes_total`
- `duration_ms`
- `errors`

### JSON
Single JSON document:
- `target`
- `objects[]`
- `stats`
- `errors[]`

### JSONL
One JSON object per line:
- object rows
- final summary row with `"type":"summary"`

### Search results output
For each match:
- `key`
- `url`
- `match_type` (`text` or `regex`)
- `matched_term` (for wordlist mode)
- `occurrences`
- `line_number` (if line-based decode possible)
- `excerpt`

## 7) Error Model and Exit Codes
- `0`: success (including empty buckets)
- `1`: operational failure (network/protocol/parse/fatal)
- `2`: partial success (some objects failed)
- `3`: invalid CLI usage

Error records should include:
- operation (`list`, `get`, `scan`)
- key (if relevant)
- HTTP status
- reason

## 8) Security and Safety Notes
- Respect timeouts and per-object byte limits by default.
- Enforce global memory cap with default `250MB` unless overridden.
- Treat binary content conservatively during text search.
- For `--extensions`, parse selected files as raw text bytes with best-effort UTF-8 handling.
- For `--gzip`, decompress only when safe and bounded by byte limits.
- Never print auth secrets/tokens in logs or output.
- Bruteforce mode must be used only on authorized targets.
- Do not log full sensitive matches unless explicitly requested.
- Surface `403/401` clearly to distinguish from missing objects.

## 9) Suggested Dependencies/Tools
- Go 1.22+ (project currently Go-based).
- CLI framework: `cobra` (required).
- HTTP: stdlib `net/http` with tuned transport.
- XML parsing: stdlib `encoding/xml`.
- Streaming/scanning: `bufio`, `io`, `regexp`.
- Structured logging/output: stdlib `encoding/json`.
- Concurrency/rate control: goroutines + worker pools + `x/time/rate`.

Recommendation: use raw HTTP + stdlib parsing first; keep dependencies minimal outside Cobra and optional signing helpers.

## 10) Open Questions (to finalize before implementation)
- Should default output include full URLs or key-only (URLs behind a flag)? full url
