package s3http

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/leofvo/gobucket/internal/config"
)

func TestListAllV2(t *testing.T) {
	t.Parallel()

	client, err := NewClient(config.RuntimeConfig{
		Timeout:   2 * time.Second,
		UserAgent: "test-agent",
		Burst:     1,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if got := req.URL.Query().Get("list-type"); got != "2" {
			t.Fatalf("expected list-type=2 got %q", got)
		}
		xml := `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <IsTruncated>false</IsTruncated>
  <Contents>
    <Key>foo.txt</Key>
    <LastModified>2024-07-17T08:33:57.857Z</LastModified>
    <ETag>"abc"</ETag>
    <Size>12</Size>
  </Contents>
</ListBucketResult>`
		return &http.Response{
			StatusCode: 200,
			Body:       io.NopCloser(strings.NewReader(xml)),
			Header:     make(http.Header),
		}, nil
	})

	objects, errs, err := client.ListAll(context.Background(), "https://bucket.example.com", ListOptions{})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if len(objects) != 1 {
		t.Fatalf("expected 1 object got %d", len(objects))
	}
	if objects[0].Key != "foo.txt" {
		t.Fatalf("unexpected key %q", objects[0].Key)
	}
	if !strings.Contains(objects[0].URL, "/foo.txt") {
		t.Fatalf("unexpected object url %q", objects[0].URL)
	}
}

func TestListAllFolderOnly(t *testing.T) {
	t.Parallel()

	client, err := NewClient(config.RuntimeConfig{
		Timeout: 2 * time.Second,
		Burst:   1,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if got := req.URL.Query().Get("delimiter"); got != "/" {
			t.Fatalf("expected delimiter=/ got %q", got)
		}
		xml := `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <IsTruncated>false</IsTruncated>
  <CommonPrefixes><Prefix>logs/</Prefix></CommonPrefixes>
  <CommonPrefixes><Prefix>archive/</Prefix></CommonPrefixes>
</ListBucketResult>`
		return &http.Response{
			StatusCode: 200,
			Body:       io.NopCloser(strings.NewReader(xml)),
			Header:     make(http.Header),
		}, nil
	})

	objects, errs, err := client.ListAll(context.Background(), "https://bucket.example.com", ListOptions{FolderOnly: true})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if len(objects) != 2 {
		t.Fatalf("expected 2 folders got %d", len(objects))
	}
	if objects[0].Type != "folder" || objects[1].Type != "folder" {
		t.Fatalf("expected folder types")
	}
}

func TestBuildObjectURL(t *testing.T) {
	t.Parallel()

	u, _ := url.Parse("https://bucket.example.com")
	got := buildObjectURL(*u, "a folder/file name.txt")
	want := "https://bucket.example.com/a%20folder/file%20name.txt"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
