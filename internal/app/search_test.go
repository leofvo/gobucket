package app

import (
	"compress/gzip"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/model"
)

func TestSearcherText(t *testing.T) {
	t.Parallel()

	s, err := newSearcher(config.RuntimeConfig{SearchText: "secret"})
	if err != nil {
		t.Fatalf("new searcher: %v", err)
	}

	matches := s.Search(model.ObjectRecord{Key: "a.txt", URL: "https://x/a.txt"}, []byte("secret test secret"), make(http.Header))
	if len(matches) != 1 {
		t.Fatalf("expected 1 match got %d", len(matches))
	}
	if matches[0].Occurrences != 2 {
		t.Fatalf("expected 2 occurrences got %d", matches[0].Occurrences)
	}
}

func TestSearcherWordlist(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	wordlist := filepath.Join(dir, "words.txt")
	if err := os.WriteFile(wordlist, []byte("alpha\nbeta\n"), 0o644); err != nil {
		t.Fatalf("write wordlist: %v", err)
	}

	s, err := newSearcher(config.RuntimeConfig{SearchWordlistPath: wordlist})
	if err != nil {
		t.Fatalf("new searcher: %v", err)
	}

	matches := s.Search(model.ObjectRecord{Key: "a.txt", URL: "https://x/a.txt"}, []byte("alpha beta alpha"), make(http.Header))
	if len(matches) != 2 {
		t.Fatalf("expected 2 terms got %d", len(matches))
	}
}

func TestSearcherGzip(t *testing.T) {
	t.Parallel()

	var payload []byte
	{
		file := t.TempDir() + "/p.gz"
		f, err := os.Create(file)
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		zw := gzip.NewWriter(f)
		if _, err := zw.Write([]byte("token token")); err != nil {
			t.Fatalf("write gz: %v", err)
		}
		_ = zw.Close()
		_ = f.Close()
		payload, err = os.ReadFile(file)
		if err != nil {
			t.Fatalf("read gz: %v", err)
		}
	}

	s, err := newSearcher(config.RuntimeConfig{SearchText: "token", Gzip: true})
	if err != nil {
		t.Fatalf("new searcher: %v", err)
	}
	headers := make(http.Header)
	headers.Set("Content-Encoding", "gzip")

	matches := s.Search(model.ObjectRecord{Key: "dump.gz", URL: "https://x/dump.gz"}, payload, headers)
	if len(matches) != 1 || matches[0].Occurrences != 2 {
		t.Fatalf("unexpected matches: %+v", matches)
	}
}
