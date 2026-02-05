package app

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"

	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/model"
	"github.com/leofvo/gobucket/internal/s3http"
)

func runBruteforce(ctx context.Context, client *s3http.Client, cfg config.RuntimeConfig, errorsOut []model.ErrorRecord) ([]model.DiscoveryRecord, []model.ErrorRecord) {
	candidates, err := loadBruteforceCandidates(cfg.BFWordlistPath, cfg.BFExtensionsCSV)
	if err != nil {
		return nil, append(errorsOut, model.ErrorRecord{
			Operation: "validate",
			Reason:    err.Error(),
			Fatal:     true,
		})
	}
	statusMap, err := parseStatusCodeSet(cfg.BFStatusCodesCSV)
	if err != nil {
		return nil, append(errorsOut, model.ErrorRecord{
			Operation: "validate",
			Reason:    err.Error(),
			Fatal:     true,
		})
	}

	base, err := url.Parse(cfg.TargetURL)
	if err != nil {
		return nil, append(errorsOut, model.ErrorRecord{
			Operation: "validate",
			Reason:    fmt.Sprintf("invalid target URL: %v", err),
			Fatal:     true,
		})
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, cfg.Concurrency)
	discoveries := make([]model.DiscoveryRecord, 0)
	method := strings.ToUpper(strings.TrimSpace(cfg.BFMethod))
	if method == "" {
		method = "HEAD"
	}

	for _, candidate := range candidates {
		wg.Add(1)
		sem <- struct{}{}
		go func(candidate string) {
			defer wg.Done()
			defer func() { <-sem }()

			target := buildBruteforceURL(*base, candidate)
			status, _, err := client.ProbeObject(ctx, method, target)
			if err != nil {
				mu.Lock()
				errorsOut = append(errorsOut, model.ErrorRecord{
					Operation: "probe",
					Key:       candidate,
					URL:       target,
					Reason:    err.Error(),
				})
				mu.Unlock()
				return
			}

			if _, ok := statusMap[status]; !ok {
				return
			}

			mu.Lock()
			discoveries = append(discoveries, model.DiscoveryRecord{
				Key:        candidate,
				URL:        target,
				StatusCode: status,
				Method:     method,
			})
			mu.Unlock()
		}(candidate)
	}

	wg.Wait()
	return discoveries, errorsOut
}

func loadBruteforceCandidates(wordlistPath, extensionsCSV string) ([]string, error) {
	raw, err := os.ReadFile(wordlistPath)
	if err != nil {
		return nil, err
	}

	extensions := parseExtensions(extensionsCSV)
	extensionList := make([]string, 0, len(extensions))
	for ext := range extensions {
		extensionList = append(extensionList, ext)
	}

	seen := make(map[string]struct{})
	out := make([]string, 0)

	for _, line := range strings.Split(string(raw), "\n") {
		key := strings.TrimSpace(line)
		if key == "" || strings.HasPrefix(key, "#") {
			continue
		}
		key = strings.TrimPrefix(key, "/")

		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			out = append(out, key)
		}

		if strings.Contains(path.Base(key), ".") {
			continue
		}
		for _, ext := range extensionList {
			expanded := key + ext
			if _, ok := seen[expanded]; ok {
				continue
			}
			seen[expanded] = struct{}{}
			out = append(out, expanded)
		}
	}
	return out, nil
}

func parseStatusCodeSet(raw string) (map[int]struct{}, error) {
	out := make(map[int]struct{})
	for _, part := range strings.Split(raw, ",") {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		code, err := strconv.Atoi(item)
		if err != nil {
			return nil, fmt.Errorf("invalid status code %q", item)
		}
		out[code] = struct{}{}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty --bf-status-codes")
	}
	return out, nil
}

func buildBruteforceURL(base url.URL, key string) string {
	base.RawQuery = ""
	clean := strings.TrimSuffix(base.Path, "/")
	base.Path = clean + "/" + key
	return base.String()
}
