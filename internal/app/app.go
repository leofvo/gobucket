package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/model"
	"github.com/leofvo/gobucket/internal/s3http"
)

const (
	ExitSuccess            = 0
	ExitOperationalFailure = 1
	ExitPartialSuccess     = 2
	ExitInvalidUsage       = 3
)

type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	return e.Err.Error()
}

type Result struct {
	ExitCode int
}

func Run(ctx context.Context, cfg config.RuntimeConfig) (Result, error) {
	client, err := s3http.NewClient(cfg)
	if err != nil {
		return Result{}, &ExitError{Code: ExitInvalidUsage, Err: err}
	}

	start := time.Now()
	var objects []model.ObjectRecord
	var matches []model.MatchRecord
	var discoveries []model.DiscoveryRecord
	errorsOut := make([]model.ErrorRecord, 0)

	if cfg.Bruteforce {
		discoveries, errorsOut = runBruteforce(ctx, client, cfg, errorsOut)
		stats := buildStats(objects, matches, discoveries, errorsOut, start)
		if err := renderOutput(cfg, objects, matches, discoveries, stats, errorsOut); err != nil {
			return Result{}, &ExitError{Code: ExitOperationalFailure, Err: err}
		}
		if len(errorsOut) > 0 {
			return Result{ExitCode: ExitPartialSuccess}, nil
		}
		return Result{ExitCode: ExitSuccess}, nil
	}

	var include, exclude *regexp.Regexp
	if cfg.IncludePattern != "" {
		include = regexp.MustCompile(cfg.IncludePattern)
	}
	if cfg.ExcludePattern != "" {
		exclude = regexp.MustCompile(cfg.ExcludePattern)
	}

	objects, errorsOut, err = client.ListAll(ctx, cfg.TargetURL, s3http.ListOptions{
		FolderOnly: cfg.FolderOnly,
		Include:    include,
		Exclude:    exclude,
		MaxObjects: cfg.MaxObjects,
	})
	if err != nil {
		return Result{}, &ExitError{Code: ExitOperationalFailure, Err: err}
	}

	if isSearchMode(cfg) {
		matches, errorsOut = runSearch(ctx, client, cfg, objects, errorsOut)
	} else if strings.TrimSpace(cfg.DownloadDir) != "" {
		errorsOut = runDownload(ctx, client, cfg, objects, errorsOut)
	}

	stats := buildStats(objects, matches, discoveries, errorsOut, start)
	if err := renderOutput(cfg, objects, matches, discoveries, stats, errorsOut); err != nil {
		return Result{}, &ExitError{Code: ExitOperationalFailure, Err: err}
	}

	if len(errorsOut) > 0 {
		return Result{ExitCode: ExitPartialSuccess}, nil
	}
	return Result{ExitCode: ExitSuccess}, nil
}

func buildStats(objects []model.ObjectRecord, matches []model.MatchRecord, discoveries []model.DiscoveryRecord, errorsOut []model.ErrorRecord, startedAt time.Time) model.Stats {
	stats := model.Stats{
		DurationMS:       time.Since(startedAt).Milliseconds(),
		ErrorsTotal:      len(errorsOut),
		MatchesTotal:     len(matches),
		DiscoveriesTotal: len(discoveries),
	}
	for _, obj := range objects {
		if obj.Type == "folder" {
			stats.FoldersTotal++
		} else {
			stats.ObjectsTotal++
		}
		stats.BytesTotal += obj.Size
	}
	return stats
}

func runSearch(ctx context.Context, client *s3http.Client, cfg config.RuntimeConfig, objects []model.ObjectRecord, errorsOut []model.ErrorRecord) ([]model.MatchRecord, []model.ErrorRecord) {
	searcher, err := newSearcher(cfg)
	if err != nil {
		return nil, append(errorsOut, model.ErrorRecord{
			Operation: "validate",
			Reason:    err.Error(),
			Fatal:     true,
		})
	}

	sem := make(chan struct{}, cfg.Concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	matches := make([]model.MatchRecord, 0)

	for _, obj := range objects {
		if obj.Type == "folder" || strings.HasSuffix(obj.Key, "/") {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(obj model.ObjectRecord) {
			defer wg.Done()
			defer func() { <-sem }()

			body, _, hdr, err := client.GetObject(ctx, obj.URL, cfg.MaxBytesPerObject)
			if err != nil {
				mu.Lock()
				errorsOut = append(errorsOut, model.ErrorRecord{
					Operation: "scan",
					Key:       obj.Key,
					URL:       obj.URL,
					Reason:    err.Error(),
					Fatal:     false,
				})
				mu.Unlock()
				return
			}

			objMatches := searcher.Search(obj, body, hdr)
			if len(objMatches) == 0 {
				return
			}

			mu.Lock()
			matches = append(matches, objMatches...)
			mu.Unlock()
		}(obj)
	}
	wg.Wait()

	slices.SortFunc(matches, func(a, b model.MatchRecord) int {
		if a.Key < b.Key {
			return -1
		}
		if a.Key > b.Key {
			return 1
		}
		if a.MatchedTerm < b.MatchedTerm {
			return -1
		}
		if a.MatchedTerm > b.MatchedTerm {
			return 1
		}
		return 0
	})

	return matches, errorsOut
}

func renderOutput(cfg config.RuntimeConfig, objects []model.ObjectRecord, matches []model.MatchRecord, discoveries []model.DiscoveryRecord, stats model.Stats, errorsOut []model.ErrorRecord) error {
	switch cfg.Format {
	case "found":
		if isSearchMode(cfg) {
			for _, line := range buildSearchFoundLines(matches) {
				fmt.Fprintln(os.Stdout, line)
			}
		} else if cfg.Bruteforce {
			for _, hit := range discoveries {
				fmt.Fprintf(os.Stdout, "[FOUND] %s | %s\n", hit.Key, hit.URL)
			}
		} else {
			for _, obj := range objects {
				if cfg.LinksOnly {
					fmt.Fprintln(os.Stdout, obj.URL)
					continue
				}
				fmt.Fprintf(os.Stdout, "[FOUND] %s | %s\n", obj.Name, obj.URL)
			}
		}
		fmt.Fprintf(os.Stderr, "objects_total=%d discoveries_total=%d bytes_total=%d duration_ms=%d errors=%d\n", stats.ObjectsTotal+stats.FoldersTotal, stats.DiscoveriesTotal, stats.BytesTotal, stats.DurationMS, stats.ErrorsTotal)
		maxErrorPreview := 5
		if len(errorsOut) > 0 {
			for i, item := range errorsOut {
				if i >= maxErrorPreview {
					break
				}
				fmt.Fprintf(os.Stderr, "error[%d]=op:%s key:%s reason:%s\n", i+1, item.Operation, item.Key, item.Reason)
			}
			if len(errorsOut) > maxErrorPreview {
				fmt.Fprintf(os.Stderr, "error_preview_truncated=%d\n", len(errorsOut)-maxErrorPreview)
			}
		}
	case "json":
		var summary []model.MatchSummary
		if isSearchMode(cfg) {
			summary = buildMatchSummary(matches)
		}
		payload := model.RunOutputJSON{
			Target:       cfg.TargetURL,
			Mode:         chooseMode(cfg),
			Objects:      objects,
			Discoveries:  discoveries,
			Matches:      matches,
			MatchSummary: summary,
			Stats:        stats,
			Errors:       errorsOut,
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(payload); err != nil {
			return err
		}
	case "jsonl":
		encoder := json.NewEncoder(os.Stdout)
		for _, obj := range objects {
			row := map[string]any{
				"type":   "object",
				"object": obj,
			}
			if err := encoder.Encode(row); err != nil {
				return err
			}
		}
		for _, match := range matches {
			row := map[string]any{
				"type":  "match",
				"match": match,
			}
			if err := encoder.Encode(row); err != nil {
				return err
			}
		}
		for _, hit := range discoveries {
			row := map[string]any{
				"type":      "discovery",
				"discovery": hit,
			}
			if err := encoder.Encode(row); err != nil {
				return err
			}
		}
		for _, item := range errorsOut {
			row := map[string]any{
				"type":  "error",
				"error": item,
			}
			if err := encoder.Encode(row); err != nil {
				return err
			}
		}
		return encoder.Encode(map[string]any{
			"type":  "summary",
			"stats": stats,
		})
	default:
		return fmt.Errorf("unsupported format %q", cfg.Format)
	}
	return nil
}

func buildSearchFoundLines(matches []model.MatchRecord) []string {
	type keywordHit struct {
		term        string
		occurrences int
	}
	type grouped struct {
		key      string
		url      string
		keywords []keywordHit
	}

	byKey := make(map[string]*grouped)
	keys := make([]string, 0)

	for _, match := range matches {
		item, ok := byKey[match.Key]
		if !ok {
			item = &grouped{
				key:      match.Key,
				url:      match.URL,
				keywords: make([]keywordHit, 0),
			}
			byKey[match.Key] = item
			keys = append(keys, match.Key)
		}
		item.keywords = append(item.keywords, keywordHit{
			term:        match.MatchedTerm,
			occurrences: match.Occurrences,
		})
	}

	slices.Sort(keys)
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		item := byKey[key]
		slices.SortFunc(item.keywords, func(a, b keywordHit) int {
			if a.term < b.term {
				return -1
			}
			if a.term > b.term {
				return 1
			}
			return 0
		})

		chunks := make([]string, 0, len(item.keywords))
		for _, kw := range item.keywords {
			chunks = append(chunks, fmt.Sprintf("%s/%d", kw.term, kw.occurrences))
		}

		out = append(out, fmt.Sprintf("[FOUND] %s | %s | keywords: %s", item.key, item.url, strings.Join(chunks, ", ")))
	}

	return out
}

func buildMatchSummary(matches []model.MatchRecord) []model.MatchSummary {
	type summaryEntry struct {
		keywords []model.KeywordCount
		url      string
	}

	byKey := make(map[string]*summaryEntry)
	keys := make([]string, 0)

	for _, match := range matches {
		item, ok := byKey[match.Key]
		if !ok {
			item = &summaryEntry{url: match.URL, keywords: make([]model.KeywordCount, 0)}
			byKey[match.Key] = item
			keys = append(keys, match.Key)
		}
		item.keywords = append(item.keywords, model.KeywordCount{
			Word:        match.MatchedTerm,
			Occurrences: match.Occurrences,
		})
	}

	slices.Sort(keys)
	out := make([]model.MatchSummary, 0, len(keys))
	for _, key := range keys {
		item := byKey[key]
		slices.SortFunc(item.keywords, func(a, b model.KeywordCount) int {
			if a.Word < b.Word {
				return -1
			}
			if a.Word > b.Word {
				return 1
			}
			return 0
		})

		out = append(out, model.MatchSummary{
			Key:      key,
			URL:      item.url,
			Keywords: item.keywords,
		})
	}

	return out
}

func chooseMode(cfg config.RuntimeConfig) string {
	if isSearchMode(cfg) {
		return "search"
	}
	if cfg.Bruteforce {
		return "bruteforce"
	}
	if cfg.FolderOnly {
		return "folder"
	}
	if strings.TrimSpace(cfg.DownloadDir) != "" {
		return "download"
	}
	return "list"
}

func isSearchMode(cfg config.RuntimeConfig) bool {
	return strings.TrimSpace(cfg.SearchText) != "" || strings.TrimSpace(cfg.SearchRegex) != "" || strings.TrimSpace(cfg.SearchWordlistPath) != ""
}
