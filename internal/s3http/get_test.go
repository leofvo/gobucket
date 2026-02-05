package s3http

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/leofvo/gobucket/internal/config"
)

func TestDownloadObject(t *testing.T) {
	t.Parallel()

	client, err := NewClient(config.RuntimeConfig{
		Timeout: 2 * time.Second,
		Burst:   1,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 200,
			Body:       io.NopCloser(strings.NewReader("hello-world")),
			Header:     make(http.Header),
		}, nil
	})

	var out bytes.Buffer
	_, _, written, err := client.DownloadObject(context.Background(), "https://bucket.example.com/a.txt", &out)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if written != int64(len("hello-world")) {
		t.Fatalf("unexpected written: %d", written)
	}
	if out.String() != "hello-world" {
		t.Fatalf("unexpected content: %q", out.String())
	}
}

func TestProbeObject(t *testing.T) {
	t.Parallel()

	client, err := NewClient(config.RuntimeConfig{
		Timeout: 2 * time.Second,
		Burst:   1,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodHead {
			t.Fatalf("expected HEAD got %s", req.Method)
		}
		return &http.Response{
			StatusCode: 403,
			Body:       io.NopCloser(strings.NewReader("")),
			Header:     make(http.Header),
		}, nil
	})

	status, _, err := client.ProbeObject(context.Background(), "HEAD", "https://bucket.example.com/a.txt")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if status != 403 {
		t.Fatalf("expected 403 got %d", status)
	}
}
