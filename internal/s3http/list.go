package s3http

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/model"
)

type Client struct {
	httpClient *http.Client
	userAgent  string
	headers    http.Header
	rateTick   <-chan time.Time
}

func NewClient(cfg config.RuntimeConfig) (*Client, error) {
	transport := &http.Transport{
		TLSClientConfig: nil,
	}
	if cfg.Insecure {
		transport.TLSClientConfig = insecureTLSConfig()
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   cfg.Timeout,
	}

	headers := make(http.Header)
	for _, raw := range cfg.Headers {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid --header value %q", raw)
		}
		headers.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
	}

	var rateTick <-chan time.Time
	if cfg.RateLimit > 0 {
		interval := time.Duration(float64(time.Second) / cfg.RateLimit)
		ticker := time.NewTicker(interval)
		rateTick = ticker.C
	}

	return &Client{
		httpClient: httpClient,
		userAgent:  cfg.UserAgent,
		headers:    headers,
		rateTick:   rateTick,
	}, nil
}

type ListOptions struct {
	FolderOnly bool
	Include    *regexp.Regexp
	Exclude    *regexp.Regexp
	MaxObjects int
}

func (c *Client) ListAll(ctx context.Context, rawURL string, opts ListOptions) ([]model.ObjectRecord, []model.ErrorRecord, error) {
	baseURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, nil, err
	}

	objects, errs, err := c.listV2(ctx, baseURL, opts)
	if err == nil {
		return objects, errs, nil
	}
	if !isV2FallbackCandidate(err) {
		return nil, errs, err
	}
	return c.listV1(ctx, baseURL, opts)
}

func (c *Client) listV2(ctx context.Context, baseURL *url.URL, opts ListOptions) ([]model.ObjectRecord, []model.ErrorRecord, error) {
	out := make([]model.ObjectRecord, 0)
	errorsOut := make([]model.ErrorRecord, 0)

	var token string
	for {
		q := baseURL.Query()
		q.Set("list-type", "2")
		if opts.FolderOnly {
			q.Set("delimiter", "/")
		}
		if token != "" {
			q.Set("continuation-token", token)
		}

		body, status, reqURL, err := c.doListRequest(ctx, baseURL, q)
		if err != nil {
			return nil, errorsOut, err
		}
		if status >= 400 {
			return nil, append(errorsOut, model.ErrorRecord{
				Operation:  "list",
				URL:        reqURL,
				StatusCode: status,
				Reason:     fmt.Sprintf("list request failed: %d", status),
				Fatal:      true,
			}), fmt.Errorf("v2 list failed with status %d", status)
		}

		var parsed listBucketResult
		if err := xml.Unmarshal(body, &parsed); err != nil {
			return nil, errorsOut, fmt.Errorf("cannot parse list xml: %w", err)
		}

		if opts.FolderOnly {
			for _, prefix := range parsed.CommonPrefixes {
				obj := newFolderRecord(*baseURL, prefix.Prefix)
				if keepObject(obj.Key, opts.Include, opts.Exclude) {
					out = append(out, obj)
				}
			}
		} else {
			for _, item := range parsed.Contents {
				obj := newObjectRecord(*baseURL, item)
				if keepObject(obj.Key, opts.Include, opts.Exclude) {
					out = append(out, obj)
				}
			}
		}

		if opts.MaxObjects > 0 && len(out) >= opts.MaxObjects {
			return out[:opts.MaxObjects], errorsOut, nil
		}

		if !parsed.IsTruncated {
			break
		}
		token = strings.TrimSpace(parsed.NextContinuationToken)
		if token == "" {
			break
		}

	}

	return out, errorsOut, nil
}

func (c *Client) listV1(ctx context.Context, baseURL *url.URL, opts ListOptions) ([]model.ObjectRecord, []model.ErrorRecord, error) {
	out := make([]model.ObjectRecord, 0)
	errorsOut := make([]model.ErrorRecord, 0)

	var marker string
	for {
		q := baseURL.Query()
		if opts.FolderOnly {
			q.Set("delimiter", "/")
		}
		if marker != "" {
			q.Set("marker", marker)
		}

		body, status, reqURL, err := c.doListRequest(ctx, baseURL, q)
		if err != nil {
			return nil, errorsOut, err
		}
		if status >= 400 {
			return nil, append(errorsOut, model.ErrorRecord{
				Operation:  "list",
				URL:        reqURL,
				StatusCode: status,
				Reason:     fmt.Sprintf("list request failed: %d", status),
				Fatal:      true,
			}), fmt.Errorf("v1 list failed with status %d", status)
		}

		var parsed listBucketResult
		if err := xml.Unmarshal(body, &parsed); err != nil {
			return nil, errorsOut, fmt.Errorf("cannot parse list xml: %w", err)
		}

		lastKey := ""
		if opts.FolderOnly {
			for _, prefix := range parsed.CommonPrefixes {
				obj := newFolderRecord(*baseURL, prefix.Prefix)
				if keepObject(obj.Key, opts.Include, opts.Exclude) {
					out = append(out, obj)
				}
				lastKey = prefix.Prefix
			}
		} else {
			for _, item := range parsed.Contents {
				obj := newObjectRecord(*baseURL, item)
				if keepObject(obj.Key, opts.Include, opts.Exclude) {
					out = append(out, obj)
				}
				lastKey = item.Key
			}
		}

		if opts.MaxObjects > 0 && len(out) >= opts.MaxObjects {
			return out[:opts.MaxObjects], errorsOut, nil
		}

		if !parsed.IsTruncated {
			break
		}
		marker = strings.TrimSpace(parsed.NextMarker)
		if marker == "" {
			marker = lastKey
		}
		if marker == "" {
			break
		}
	}

	return out, errorsOut, nil
}

func (c *Client) doListRequest(ctx context.Context, baseURL *url.URL, q url.Values) ([]byte, int, string, error) {
	if c.rateTick != nil {
		select {
		case <-ctx.Done():
			return nil, 0, "", ctx.Err()
		case <-c.rateTick:
		}
	}

	u := *baseURL
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, 0, u.String(), err
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	for key, values := range c.headers {
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, u.String(), err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, u.String(), err
	}
	return body, resp.StatusCode, u.String(), nil
}

type listBucketResult struct {
	IsTruncated           bool          `xml:"IsTruncated"`
	NextContinuationToken string        `xml:"NextContinuationToken"`
	NextMarker            string        `xml:"NextMarker"`
	Contents              []listContent `xml:"Contents"`
	CommonPrefixes        []listPrefix  `xml:"CommonPrefixes"`
}

type listPrefix struct {
	Prefix string `xml:"Prefix"`
}

type listContent struct {
	Key          string `xml:"Key"`
	LastModified string `xml:"LastModified"`
	ETag         string `xml:"ETag"`
	Size         int64  `xml:"Size"`
}

func newFolderRecord(baseURL url.URL, key string) model.ObjectRecord {
	return model.ObjectRecord{
		Name: key,
		Key:  key,
		URL:  buildObjectURL(baseURL, key),
		Type: "folder",
	}
}

func newObjectRecord(baseURL url.URL, in listContent) model.ObjectRecord {
	objectType := "file"
	if strings.HasSuffix(in.Key, "/") {
		objectType = "folder"
	}
	return model.ObjectRecord{
		Name:         in.Key,
		Key:          in.Key,
		URL:          buildObjectURL(baseURL, in.Key),
		Type:         objectType,
		Size:         in.Size,
		LastModified: in.LastModified,
		ETag:         in.ETag,
	}
}

func buildObjectURL(baseURL url.URL, key string) string {
	u := baseURL
	u.RawQuery = ""
	clean := strings.TrimSuffix(u.Path, "/")
	u.Path = clean + "/" + key
	if strings.HasSuffix(key, "/") && !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	return u.String()
}

func keepObject(key string, include, exclude *regexp.Regexp) bool {
	if include != nil && !include.MatchString(key) {
		return false
	}
	if exclude != nil && exclude.MatchString(key) {
		return false
	}
	return true
}

func isV2FallbackCandidate(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "v2 list failed")
}
