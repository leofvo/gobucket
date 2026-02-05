package app

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/model"
)

func TestRenderOutputFound(t *testing.T) {
	cfg := config.RuntimeConfig{Format: "found"}
	objects := []model.ObjectRecord{
		{Name: "foo.txt", URL: "https://bucket.example.com/foo.txt", Type: "file", Size: 10},
	}
	stats := model.Stats{ObjectsTotal: 1, BytesTotal: 10}

	stdoutOld := os.Stdout
	stderrOld := os.Stderr
	defer func() {
		os.Stdout = stdoutOld
		os.Stderr = stderrOld
	}()

	stdoutReader, stdoutWriter, _ := os.Pipe()
	stderrReader, stderrWriter, _ := os.Pipe()
	os.Stdout = stdoutWriter
	os.Stderr = stderrWriter

	if err := renderOutput(cfg, objects, nil, nil, stats, nil); err != nil {
		t.Fatalf("render: %v", err)
	}

	_ = stdoutWriter.Close()
	_ = stderrWriter.Close()

	var out bytes.Buffer
	var errOut bytes.Buffer
	_, _ = out.ReadFrom(stdoutReader)
	_, _ = errOut.ReadFrom(stderrReader)

	if !strings.Contains(out.String(), "[FOUND] foo.txt | https://bucket.example.com/foo.txt") {
		t.Fatalf("unexpected stdout: %q", out.String())
	}
	if !strings.Contains(errOut.String(), "objects_total=1") {
		t.Fatalf("unexpected stderr: %q", errOut.String())
	}
}

func TestRenderOutputFoundSearch(t *testing.T) {
	cfg := config.RuntimeConfig{Format: "found", SearchText: "secret"}
	stats := model.Stats{ObjectsTotal: 1, MatchesTotal: 1}
	matches := []model.MatchRecord{
		{
			Key:         "foo.txt",
			URL:         "https://bucket.example.com/foo.txt",
			MatchedTerm: "secret",
			Occurrences: 2,
		},
	}

	stdoutOld := os.Stdout
	stderrOld := os.Stderr
	defer func() {
		os.Stdout = stdoutOld
		os.Stderr = stderrOld
	}()

	stdoutReader, stdoutWriter, _ := os.Pipe()
	_, stderrWriter, _ := os.Pipe()
	os.Stdout = stdoutWriter
	os.Stderr = stderrWriter

	if err := renderOutput(cfg, nil, matches, nil, stats, nil); err != nil {
		t.Fatalf("render: %v", err)
	}

	_ = stdoutWriter.Close()
	_ = stderrWriter.Close()

	var out bytes.Buffer
	_, _ = out.ReadFrom(stdoutReader)
	if !strings.Contains(out.String(), "[FOUND] foo.txt | https://bucket.example.com/foo.txt | keywords: secret/2") {
		t.Fatalf("unexpected stdout: %q", out.String())
	}
}

func TestBuildSearchFoundLinesGroupsKeywords(t *testing.T) {
	t.Parallel()

	lines := buildSearchFoundLines([]model.MatchRecord{
		{Key: "a.txt", URL: "https://bucket/a.txt", MatchedTerm: "beta", Occurrences: 3},
		{Key: "a.txt", URL: "https://bucket/a.txt", MatchedTerm: "alpha", Occurrences: 1},
		{Key: "b.txt", URL: "https://bucket/b.txt", MatchedTerm: "zeta", Occurrences: 2},
	})

	if len(lines) != 2 {
		t.Fatalf("expected 2 lines got %d", len(lines))
	}
	if lines[0] != "[FOUND] a.txt | https://bucket/a.txt | keywords: alpha/1, beta/3" {
		t.Fatalf("unexpected line[0]: %q", lines[0])
	}
	if lines[1] != "[FOUND] b.txt | https://bucket/b.txt | keywords: zeta/2" {
		t.Fatalf("unexpected line[1]: %q", lines[1])
	}
}

func TestBuildMatchSummary(t *testing.T) {
	t.Parallel()

	summary := buildMatchSummary([]model.MatchRecord{
		{Key: "a.txt", URL: "https://bucket/a.txt", MatchedTerm: "beta", Occurrences: 2},
		{Key: "a.txt", URL: "https://bucket/a.txt", MatchedTerm: "alpha", Occurrences: 1},
	})

	if len(summary) != 1 {
		t.Fatalf("expected 1 summary entry got %d", len(summary))
	}
	if summary[0].Key != "a.txt" {
		t.Fatalf("unexpected key %q", summary[0].Key)
	}
	if len(summary[0].Keywords) != 2 {
		t.Fatalf("expected 2 keywords got %d", len(summary[0].Keywords))
	}
	if summary[0].Keywords[0].Word != "alpha" || summary[0].Keywords[0].Occurrences != 1 {
		t.Fatalf("unexpected keyword[0]: %+v", summary[0].Keywords[0])
	}
}
