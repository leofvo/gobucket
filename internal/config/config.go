package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type RuntimeConfig struct {
	TargetURL string

	Format      string
	Timeout     time.Duration
	Concurrency int
	RateLimit   float64
	Burst       int
	MaxObjects  int

	MaxMemoryBytes    int64
	MaxBytesPerObject int64

	Insecure       bool
	UserAgent      string
	Headers        []string
	IncludePattern string
	ExcludePattern string
	LinksOnly      bool
	FolderOnly     bool

	DownloadDir string
	Flatten     bool
	Overwrite   bool

	SearchText         string
	SearchRegex        string
	SearchWordlistPath string
	ContextLines       int
	TextOnly           bool
	ExtensionsCSV      string
	Gzip               bool

	AuthMode     string
	AccessKey    string
	SecretKey    string
	SessionToken string
	Region       string

	Bruteforce       bool
	BFWordlistPath   string
	BFExtensionsCSV  string
	BFMethod         string
	BFStatusCodesCSV string
}

func (c RuntimeConfig) Validate() error {
	if c.TargetURL == "" {
		return errors.New("bucket URL is required")
	}
	parsed, err := url.Parse(c.TargetURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New("bucket URL must be a valid http(s) URL")
	}

	switch c.Format {
	case "found", "json", "jsonl":
	default:
		return fmt.Errorf("invalid --format %q", c.Format)
	}

	if c.Timeout <= 0 {
		return errors.New("--timeout must be > 0")
	}
	if c.Concurrency < 1 {
		return errors.New("--concurrency must be >= 1")
	}
	if c.RateLimit < 0 {
		return errors.New("--rate-limit must be >= 0")
	}
	if c.Burst < 1 {
		return errors.New("--burst must be >= 1")
	}
	if c.MaxObjects < 0 {
		return errors.New("--max-objects must be >= 0")
	}
	if c.MaxMemoryBytes <= 0 {
		return errors.New("--max-memory must be > 0")
	}
	if c.MaxBytesPerObject <= 0 {
		return errors.New("--max-bytes-per-object must be > 0")
	}
	if c.ContextLines < 0 {
		return errors.New("--context must be >= 0")
	}

	searchCount := 0
	for _, v := range []string{c.SearchText, c.SearchRegex, c.SearchWordlistPath} {
		if strings.TrimSpace(v) != "" {
			searchCount++
		}
	}
	if searchCount > 1 {
		return errors.New("--search, --regex, and --wordlist are mutually exclusive")
	}

	if c.FolderOnly && (searchCount > 0 || c.DownloadDir != "" || c.Bruteforce) {
		return errors.New("--folder-only cannot be combined with search, download, or bruteforce")
	}
	if c.Bruteforce && (searchCount > 0 || c.DownloadDir != "") {
		return errors.New("--bruteforce cannot be combined with search or download")
	}

	if c.SearchRegex != "" {
		if _, err := regexp.Compile(c.SearchRegex); err != nil {
			return fmt.Errorf("invalid --regex: %w", err)
		}
	}
	if c.IncludePattern != "" {
		if _, err := regexp.Compile(c.IncludePattern); err != nil {
			return fmt.Errorf("invalid --include: %w", err)
		}
	}
	if c.ExcludePattern != "" {
		if _, err := regexp.Compile(c.ExcludePattern); err != nil {
			return fmt.Errorf("invalid --exclude: %w", err)
		}
	}

	switch c.AuthMode {
	case "auto", "none", "sigv4":
	default:
		return errors.New("--auth-mode must be auto|none|sigv4")
	}
	if c.AuthMode == "sigv4" && (c.AccessKey == "" || c.SecretKey == "") {
		return errors.New("--auth-mode=sigv4 requires --access-key and --secret-key")
	}

	if c.Bruteforce && strings.TrimSpace(c.BFWordlistPath) == "" {
		return errors.New("--bruteforce requires --bf-wordlist")
	}
	if c.Bruteforce {
		if _, err := os.Stat(c.BFWordlistPath); err != nil {
			return fmt.Errorf("--bf-wordlist is not readable: %w", err)
		}
		for _, part := range strings.Split(c.BFStatusCodesCSV, ",") {
			item := strings.TrimSpace(part)
			if item == "" {
				continue
			}
			if _, err := strconv.Atoi(item); err != nil {
				return fmt.Errorf("invalid --bf-status-codes value %q", item)
			}
		}
	}
	if c.Bruteforce {
		switch strings.ToUpper(c.BFMethod) {
		case "HEAD", "GET":
		default:
			return errors.New("--bf-method must be HEAD|GET")
		}
	}

	if strings.TrimSpace(c.SearchWordlistPath) != "" {
		if _, err := os.Stat(c.SearchWordlistPath); err != nil {
			return fmt.Errorf("--wordlist is not readable: %w", err)
		}
	}

	return nil
}
