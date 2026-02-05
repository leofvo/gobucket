package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/model"
	"github.com/leofvo/gobucket/internal/s3http"
)

func runDownload(ctx context.Context, client *s3http.Client, cfg config.RuntimeConfig, objects []model.ObjectRecord, errorsOut []model.ErrorRecord) []model.ErrorRecord {
	if err := os.MkdirAll(cfg.DownloadDir, 0o755); err != nil {
		return append(errorsOut, model.ErrorRecord{
			Operation: "download",
			Reason:    fmt.Sprintf("cannot create download directory: %v", err),
			Fatal:     true,
		})
	}

	sem := make(chan struct{}, cfg.Concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, obj := range objects {
		if obj.Type == "folder" || strings.HasSuffix(obj.Key, "/") {
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(obj model.ObjectRecord) {
			defer wg.Done()
			defer func() { <-sem }()

			targetPath, err := localPathFromKey(cfg.DownloadDir, obj.Key, cfg.Flatten)
			if err != nil {
				mu.Lock()
				errorsOut = append(errorsOut, model.ErrorRecord{
					Operation: "download",
					Key:       obj.Key,
					URL:       obj.URL,
					Reason:    err.Error(),
				})
				mu.Unlock()
				return
			}

			if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
				mu.Lock()
				errorsOut = append(errorsOut, model.ErrorRecord{
					Operation: "download",
					Key:       obj.Key,
					URL:       obj.URL,
					Reason:    fmt.Sprintf("cannot create parent directory: %v", err),
				})
				mu.Unlock()
				return
			}

			openFlags := os.O_CREATE | os.O_WRONLY
			if cfg.Overwrite {
				openFlags |= os.O_TRUNC
			} else {
				openFlags |= os.O_EXCL
			}

			file, err := os.OpenFile(targetPath, openFlags, 0o644)
			if err != nil {
				mu.Lock()
				errorsOut = append(errorsOut, model.ErrorRecord{
					Operation: "download",
					Key:       obj.Key,
					URL:       obj.URL,
					Reason:    fmt.Sprintf("cannot open target file: %v", err),
				})
				mu.Unlock()
				return
			}
			defer file.Close()

			if _, _, _, err := client.DownloadObject(ctx, obj.URL, file); err != nil {
				_ = os.Remove(targetPath)
				mu.Lock()
				errorsOut = append(errorsOut, model.ErrorRecord{
					Operation: "download",
					Key:       obj.Key,
					URL:       obj.URL,
					Reason:    err.Error(),
				})
				mu.Unlock()
				return
			}
		}(obj)
	}

	wg.Wait()
	return errorsOut
}

func localPathFromKey(root, key string, flatten bool) (string, error) {
	safeKey := strings.TrimPrefix(filepath.Clean("/"+key), "/")
	if safeKey == "." || safeKey == "" {
		return "", fmt.Errorf("invalid key %q", key)
	}

	if flatten {
		base := filepath.Base(safeKey)
		if base == "." || base == "" || base == "/" {
			return "", fmt.Errorf("invalid key %q", key)
		}
		return filepath.Join(root, base), nil
	}

	target := filepath.Join(root, safeKey)
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
		return "", fmt.Errorf("unsafe key path %q", key)
	}
	return target, nil
}
