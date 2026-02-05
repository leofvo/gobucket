package app

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/model"
)

type searcher struct {
	cfg        config.RuntimeConfig
	regex      *regexp.Regexp
	wordlist   []string
	extensions map[string]struct{}
	searchMode string
}

func newSearcher(cfg config.RuntimeConfig) (*searcher, error) {
	out := &searcher{
		cfg:        cfg,
		extensions: parseExtensions(cfg.ExtensionsCSV),
	}

	switch {
	case strings.TrimSpace(cfg.SearchText) != "":
		out.searchMode = "text"
	case strings.TrimSpace(cfg.SearchRegex) != "":
		out.searchMode = "regex"
		compiled, err := regexp.Compile(cfg.SearchRegex)
		if err != nil {
			return nil, err
		}
		out.regex = compiled
	case strings.TrimSpace(cfg.SearchWordlistPath) != "":
		out.searchMode = "wordlist"
		terms, err := loadWordlist(cfg.SearchWordlistPath)
		if err != nil {
			return nil, err
		}
		out.wordlist = terms
	default:
		return nil, nil
	}

	return out, nil
}

func (s *searcher) Search(obj model.ObjectRecord, body []byte, headers http.Header) []model.MatchRecord {
	content := body
	if s.cfg.Gzip && shouldAttemptGzip(obj.Key, headers, body) {
		if decompressed, ok := tryDecompressGzip(body); ok {
			content = decompressed
		}
	}

	forcedText := s.isForcedTextExtension(obj.Key)
	if s.cfg.TextOnly && !forcedText && looksBinary(content) {
		return nil
	}

	text := string(content)
	switch s.searchMode {
	case "text":
		count := strings.Count(text, s.cfg.SearchText)
		if count == 0 {
			return nil
		}
		return []model.MatchRecord{{
			Key:         obj.Key,
			URL:         obj.URL,
			MatchType:   "text",
			MatchedTerm: s.cfg.SearchText,
			Occurrences: count,
		}}
	case "regex":
		count := len(s.regex.FindAllStringIndex(text, -1))
		if count == 0 {
			return nil
		}
		return []model.MatchRecord{{
			Key:         obj.Key,
			URL:         obj.URL,
			MatchType:   "regex",
			MatchedTerm: s.cfg.SearchRegex,
			Occurrences: count,
		}}
	case "wordlist":
		matches := make([]model.MatchRecord, 0)
		for _, term := range s.wordlist {
			count := strings.Count(text, term)
			if count == 0 {
				continue
			}
			matches = append(matches, model.MatchRecord{
				Key:         obj.Key,
				URL:         obj.URL,
				MatchType:   "wordlist",
				MatchedTerm: term,
				Occurrences: count,
			})
		}
		return matches
	default:
		return nil
	}
}

func (s *searcher) isForcedTextExtension(key string) bool {
	if len(s.extensions) == 0 {
		return false
	}
	ext := strings.ToLower(filepath.Ext(key))
	_, ok := s.extensions[ext]
	return ok
}

func parseExtensions(csv string) map[string]struct{} {
	out := make(map[string]struct{})
	for _, part := range strings.Split(csv, ",") {
		p := strings.TrimSpace(strings.ToLower(part))
		if p == "" {
			continue
		}
		if !strings.HasPrefix(p, ".") {
			p = "." + p
		}
		out[p] = struct{}{}
	}
	return out
}

func loadWordlist(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0)
	for _, line := range strings.Split(string(raw), "\n") {
		item := strings.TrimSpace(line)
		if item == "" || strings.HasPrefix(item, "#") {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

func shouldAttemptGzip(key string, headers http.Header, body []byte) bool {
	if strings.Contains(strings.ToLower(headers.Get("Content-Encoding")), "gzip") {
		return true
	}
	if strings.HasSuffix(strings.ToLower(key), ".gz") {
		return true
	}
	if len(body) >= 2 && body[0] == 0x1f && body[1] == 0x8b {
		return true
	}
	return false
}

func tryDecompressGzip(body []byte) ([]byte, bool) {
	reader, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, false
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, false
	}
	return data, true
}

func looksBinary(content []byte) bool {
	if len(content) == 0 {
		return false
	}

	nonPrintable := 0
	sample := content
	if len(sample) > 2048 {
		sample = sample[:2048]
	}
	for _, b := range sample {
		if b == 0 {
			return true
		}
		if (b < 9 || (b > 13 && b < 32)) && b != '\n' && b != '\r' && b != '\t' {
			nonPrintable++
		}
	}
	return float64(nonPrintable)/float64(len(sample)) > 0.30
}
