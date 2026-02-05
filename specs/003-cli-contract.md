# CLI Contract (v1) - `gobucket`

## 1) Command Synopsis

`gobucket [flags] <bucket-url>`

- Single target URL per execution.
- Default mode is listing.
- CLI is implemented with Cobra.

## 2) Modes and Precedence

Mode flags:
- List (default): no search/download flags.
- Folder list: `--folder-only` (uses `delimiter=/`).
- Download: `--download <dir>`.
- Search text: `--search <text>`.
- Search regex: `--regex <pattern>`.
- Search wordlist: `--wordlist <file>`.
- Bruteforce: `--bruteforce --bf-wordlist <file>`.

Rules:
- `--search`, `--regex`, and `--wordlist` are mutually exclusive.
- `--download` can be combined with list filters, but not with search modes in v1.
- `--folder-only` cannot be combined with search or download.
- `--bruteforce` cannot be combined with `--folder-only`, `--download`, or search modes.

## 3) Flags (Exact Contract)

Target argument:
- `<bucket-url>` (required): `http://...` or `https://...`.

Global/runtime flags:
- `--format found|json|jsonl` (default: `found`)
- `--timeout <duration>` (default: `15s`)
- `--concurrency <int>` (default: `8`)
- `--rate-limit <float>` (default: `0`; requests/sec, `0` unlimited)
- `--burst <int>` (default: `10`)
- `--max-objects <int>` (default: `0`; `0` unlimited)
- `--max-memory <size>` (default: `250MB`)
- `--insecure` (default: `false`)
- `--user-agent <string>` (default: `gobucket/<version>`)
- `--header <k:v>` (repeatable)

Filtering flags:
- `--include <regex>`
- `--exclude <regex>`

Listing/output flags:
- `--links-only` (print URL only lines in `found` format)
- `--folder-only` (prefix listing with `delimiter=/`)

Download flags:
- `--download <dir>`
- `--flatten` (default: `false`)
- `--overwrite` (default: `false`)

Search flags:
- `--search <text>`
- `--regex <pattern>`
- `--wordlist <path>` (one term per line, empty/comment lines ignored)
- `--context <int>` (default: `0`)
- `--max-bytes-per-object <size>` (default: `10MB`)
- `--text-only` (default: `false`)
- `--extensions <csv>` (force raw-text scan by extension)
- `--gzip` (default: `false`; try gzip decompression for scan path)

Auth flags:
- `--auth-mode auto|none|sigv4` (default: `auto`)
- `--access-key <string>`
- `--secret-key <string>`
- `--session-token <string>`
- `--region <string>` (default: `us-east-1`)

Bruteforce flags:
- `--bruteforce` (default: `false`)
- `--bf-wordlist <path>` (required when `--bruteforce=true`)
- `--bf-extensions <csv>` (optional candidate expansion)
- `--bf-method HEAD|GET` (default: `HEAD`)
- `--bf-status-codes <csv-int>` (default: `200,206,301,302,403`)

## 4) Validation Rules

- URL must be valid HTTP(S).
- `--concurrency >= 1`
- `--rate-limit >= 0`
- `--burst >= 1`
- `--max-objects >= 0`
- `--max-memory > 0`
- `--max-bytes-per-object > 0`
- `--context >= 0`
- If `--auth-mode=sigv4`, require `--access-key` + `--secret-key`.
- If `--auth-mode=none`, ignore auth credentials.
- If `--wordlist` path unreadable: exit code `3`.
- If `--bruteforce` and `--bf-wordlist` missing/unreadable: exit code `3`.
- Invalid regex in `--regex`/`--include`/`--exclude`: exit code `3`.

## 5) Output Contract

### 5.1 Default `found` format

List/object hit:
- `[FOUND] <name> | <link>`

Search hit:
- `[FOUND] <name> | <link> | <keyword_or_regex> | <occurrences>`

Examples:
- `[FOUND] secrets.txt | https://bucket.example.com/secrets.txt`
- `[FOUND] config.env | https://bucket.example.com/config.env | password | 3`

Folder-only:
- `[FOUND] logs/ | https://bucket.example.com/logs/`

Bruteforce hit:
- `[FOUND] admin/.env | https://bucket.example.com/admin/.env`

Summary footer (stderr or final lines depending mode):
- `objects_total=<n> bytes_total=<n> duration_ms=<n> errors=<n>`

### 5.2 `json` format

Single JSON object:
- `target` (string)
- `mode` (string)
- `objects` (array)
- `discoveries` (array; present for bruteforce mode)
- `matches` (array; present for search modes)
- `stats` (object)
- `errors` (array)

Object entry:
- `name`, `key`, `url`, `type`, `size`, `last_modified`, `etag`

Match entry:
- `key`, `url`, `match_type`, `matched_term`, `occurrences`, `line_number`, `excerpt`

### 5.3 `jsonl` format

- One row per object/match event.
- Final summary row includes: `"type":"summary"`.

## 6) Auth Behavior

- `auto`:
  - First try unsigned requests.
  - On auth-required responses (401/403 patterns), retry signed if credentials are provided.
- `none`: unsigned only.
- `sigv4`: always sign requests.

Never log credentials/tokens.

## 7) Folder-Only Behavior

- Use list API with `delimiter=/`.
- Consume prefixes from response (`CommonPrefixes` or provider-equivalent behavior).
- Return prefixes only, not file objects.

## 8) Memory and Throughput Contract

- Global default memory budget: `250MB` (`--max-memory` overrides).
- Per-object scan cap: `--max-bytes-per-object` (default `10MB`).
- Worker pools + goroutines for list/get/scan pipeline.
- Rate-limiter applies to outbound HTTP requests.

## 9) Bruteforce Behavior

- Intended for scenarios where list operations are denied/blocked.
- Loads candidate keys from `--bf-wordlist` and optionally expands with `--bf-extensions`.
- Probes object existence using `HEAD` by default (`GET` optional).
- Treats configured status codes as discoveries and emits `[FOUND]` lines.

## 10) Exit Codes

- `0`: success (including empty results)
- `1`: fatal operational failure
- `2`: partial success (some keys failed)
- `3`: invalid CLI usage/validation error
