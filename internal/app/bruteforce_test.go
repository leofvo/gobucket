package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadBruteforceCandidates(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	wordlist := filepath.Join(dir, "keys.txt")
	content := "admin\nconfig.env\n#comment\n\nadmin\n"
	if err := os.WriteFile(wordlist, []byte(content), 0o644); err != nil {
		t.Fatalf("write wordlist: %v", err)
	}

	got, err := loadBruteforceCandidates(wordlist, ".txt,.bak")
	if err != nil {
		t.Fatalf("load candidates: %v", err)
	}

	contains := func(v string) bool {
		for _, item := range got {
			if item == v {
				return true
			}
		}
		return false
	}

	if !contains("admin") || !contains("admin.txt") || !contains("admin.bak") {
		t.Fatalf("missing expanded admin candidates: %+v", got)
	}
	if !contains("config.env") {
		t.Fatalf("missing explicit key: %+v", got)
	}
}

func TestParseStatusCodeSet(t *testing.T) {
	t.Parallel()

	got, err := parseStatusCodeSet("200, 403,302")
	if err != nil {
		t.Fatalf("parse status codes: %v", err)
	}
	if _, ok := got[200]; !ok {
		t.Fatalf("missing 200")
	}
	if _, ok := got[403]; !ok {
		t.Fatalf("missing 403")
	}
	if _, ok := got[302]; !ok {
		t.Fatalf("missing 302")
	}
}
