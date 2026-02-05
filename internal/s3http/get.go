package s3http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func (c *Client) GetObject(ctx context.Context, objectURL string, maxBytes int64) ([]byte, int, http.Header, error) {
	req, err := c.newRequest(ctx, http.MethodGet, objectURL, nil)
	if err != nil {
		return nil, 0, nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, 0, nil, err
	}
	defer resp.Body.Close()

	limit := maxBytes + 1
	reader := io.LimitReader(resp.Body, limit)
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, resp.StatusCode, resp.Header, err
	}
	if int64(len(body)) > maxBytes {
		body = body[:maxBytes]
	}

	if resp.StatusCode >= 400 {
		return body, resp.StatusCode, resp.Header, fmt.Errorf("get object failed: %d", resp.StatusCode)
	}

	return body, resp.StatusCode, resp.Header, nil
}

func (c *Client) DownloadObject(ctx context.Context, objectURL string, writer io.Writer) (int, http.Header, int64, error) {
	req, err := c.newRequest(ctx, http.MethodGet, objectURL, nil)
	if err != nil {
		return 0, nil, 0, err
	}
	resp, err := c.do(req)
	if err != nil {
		return 0, nil, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return resp.StatusCode, resp.Header, 0, fmt.Errorf("download object failed: %d", resp.StatusCode)
	}

	written, err := io.Copy(writer, resp.Body)
	if err != nil {
		return resp.StatusCode, resp.Header, written, err
	}

	return resp.StatusCode, resp.Header, written, nil
}

func (c *Client) ProbeObject(ctx context.Context, method, objectURL string) (int, http.Header, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		method = http.MethodHead
	}
	req, err := c.newRequest(ctx, method, objectURL, nil)
	if err != nil {
		return 0, nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, resp.Header, nil
}

func (c *Client) newRequest(ctx context.Context, method, objectURL string, body io.Reader) (*http.Request, error) {
	if c.rateTick != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-c.rateTick:
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, objectURL, body)
	if err != nil {
		return nil, err
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	for key, values := range c.headers {
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}
	return req, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
