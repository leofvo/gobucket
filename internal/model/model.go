package model

type ObjectRecord struct {
	Name         string `json:"name"`
	Key          string `json:"key"`
	URL          string `json:"url"`
	Type         string `json:"type"`
	Size         int64  `json:"size"`
	LastModified string `json:"last_modified,omitempty"`
	ETag         string `json:"etag,omitempty"`
}

type ErrorRecord struct {
	Operation  string `json:"operation"`
	Key        string `json:"key,omitempty"`
	URL        string `json:"url,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
	Reason     string `json:"reason"`
	Fatal      bool   `json:"fatal"`
}

type Stats struct {
	DurationMS       int64 `json:"duration_ms"`
	ObjectsTotal     int   `json:"objects_total"`
	FoldersTotal     int   `json:"folders_total"`
	DiscoveriesTotal int   `json:"discoveries_total,omitempty"`
	BytesTotal       int64 `json:"bytes_total"`
	MatchesTotal     int   `json:"matches_total,omitempty"`
	BytesScanned     int64 `json:"bytes_scanned,omitempty"`
	ErrorsTotal      int   `json:"errors_total"`
}

type MatchRecord struct {
	Key         string `json:"key"`
	URL         string `json:"url"`
	MatchType   string `json:"match_type"`
	MatchedTerm string `json:"matched_term"`
	Occurrences int    `json:"occurrences"`
	LineNumber  int    `json:"line_number,omitempty"`
	Excerpt     string `json:"excerpt,omitempty"`
}

type KeywordCount struct {
	Word        string `json:"word"`
	Occurrences int    `json:"occurrences"`
}

type MatchSummary struct {
	Key      string         `json:"key"`
	URL      string         `json:"url"`
	Keywords []KeywordCount `json:"keywords"`
}

type DiscoveryRecord struct {
	Key        string `json:"key"`
	URL        string `json:"url"`
	StatusCode int    `json:"status_code"`
	Method     string `json:"method"`
}

type RunOutputJSON struct {
	Target       string            `json:"target"`
	Mode         string            `json:"mode"`
	Objects      []ObjectRecord    `json:"objects"`
	Discoveries  []DiscoveryRecord `json:"discoveries,omitempty"`
	Matches      []MatchRecord     `json:"matches,omitempty"`
	MatchSummary []MatchSummary    `json:"match_summary,omitempty"`
	Stats        Stats             `json:"stats"`
	Errors       []ErrorRecord     `json:"errors"`
}
