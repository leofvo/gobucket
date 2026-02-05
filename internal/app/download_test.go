package app

import (
	"path/filepath"
	"testing"
)

func TestLocalPathFromKey(t *testing.T) {
	t.Parallel()

	root := filepath.Join("tmp", "downloads")

	got, err := localPathFromKey(root, "folder/file.txt", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(root, "folder", "file.txt")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLocalPathFromKeyFlatten(t *testing.T) {
	t.Parallel()

	root := filepath.Join("tmp", "downloads")
	got, err := localPathFromKey(root, "folder/file.txt", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(root, "file.txt")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
