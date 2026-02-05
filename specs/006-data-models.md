# Data Models (v1)

## 1) Core Entities

All models are Go structs with JSON tags for stable `json/jsonl` output.

## 2) Target and Runtime Models

`Target`
- `raw_url string`
- `scheme string`
- `host string`
- `bucket string`
- `base_path string`

`RuntimeConfig`
- `format string` (`found|json|jsonl`)
- `timeout time.Duration`
- `concurrency int`
- `rate_limit float64`
- `burst int`
- `max_objects int`
- `max_memory_bytes int64`
- `insecure bool`
- `user_agent string`
- `headers map[string]string`
- `include_pattern string`
- `exclude_pattern string`
- `folder_only bool`
- `links_only bool`
- `download_dir string`
- `flatten bool`
- `overwrite bool`
- `search_text string`
- `search_regex string`
- `search_wordlist_path string`
- `context_lines int`
- `max_bytes_per_object int64`
- `text_only bool`
- `extensions []string`
- `gzip bool`
- `auth_mode string` (`auto|none|sigv4`)
- `access_key string`
- `secret_key string`
- `session_token string`
- `region string`
- `bruteforce bool`
- `bf_wordlist_path string`
- `bf_extensions []string`
- `bf_method string` (`HEAD|GET`)
- `bf_status_codes []int`

## 3) Listing Models

`ObjectRecord`
- `name string` (display name)
- `key string`
- `url string`
- `type string` (`file|folder`)
- `size int64`
- `last_modified string`
- `etag string`

`ListingPage`
- `objects []ObjectRecord`
- `prefixes []string`
- `is_truncated bool`
- `next_token string`

## 4) Search Models

`MatchRecord`
- `key string`
- `url string`
- `match_type string` (`text|regex|wordlist`)
- `matched_term string`
- `occurrences int`
- `line_number int` (0 when unknown)
- `excerpt string`

`SearchResult`
- `object ObjectRecord`
- `matches []MatchRecord`

## 5) Bruteforce Models

`DiscoveryRecord`
- `key string`
- `url string`
- `status_code int`
- `method string`
- `source string` (`wordlist|extension-expansion`)

`ProbeCandidate`
- `key string`
- `source string`

## 6) Error and Stats Models

`ErrorRecord`
- `operation string` (`list|get|scan|probe|download|auth|validate`)
- `key string`
- `url string`
- `status_code int`
- `reason string`
- `fatal bool`

`Stats`
- `started_at string` (RFC3339)
- `ended_at string` (RFC3339)
- `duration_ms int64`
- `objects_total int`
- `folders_total int`
- `discoveries_total int`
- `matches_total int`
- `bytes_total int64`
- `bytes_scanned int64`
- `requests_total int`
- `errors_total int`

## 7) Output Envelope Models

`RunOutputJSON`
- `target string`
- `mode string` (`list|folder|download|search|bruteforce`)
- `objects []ObjectRecord`
- `discoveries []DiscoveryRecord` (mode `bruteforce`)
- `matches []MatchRecord` (search modes)
- `stats Stats`
- `errors []ErrorRecord`

`JSONLRow`
- `type string` (`object|discovery|match|error|summary`)
- `object *ObjectRecord`
- `discovery *DiscoveryRecord`
- `match *MatchRecord`
- `error *ErrorRecord`
- `stats *Stats`

## 8) Mapping Rules

- `found` output list line maps from `ObjectRecord` or `DiscoveryRecord`.
- Search suffix (`keyword/regex`, `occurrences`) maps from `MatchRecord`.
- `folder-only` emits `ObjectRecord` with `type=folder`, `size=0`, `etag=""`.
- Missing optional values should be zero-values in Go and omitted in custom rendering where needed.

## 9) Test Expectations for Models

- JSON keys remain stable once released.
- `Stats` counters must reconcile:
  - `errors_total == len(errors)`
  - `discoveries_total == len(discoveries)` in bruteforce mode
  - `matches_total == len(matches)` in search modes
- `ErrorRecord.operation` must always be populated.
