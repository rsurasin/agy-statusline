package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")
	content := []byte(`{"key":"value"}`)

	if err := atomicWriteFile(path, content, 0600); err != nil {
		t.Fatalf("atomicWriteFile() error: %v", err)
	}

	// Verify content.
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("content = %q, want %q", got, content)
	}

	// Verify no .tmp file remains.
	tmpPath := path + ".tmp"
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Errorf("temp file %q still exists after write", tmpPath)
	}
}

func TestShortHash(t *testing.T) {
	h1 := shortHash("/home/user/project-a")
	h2 := shortHash("/home/user/project-b")

	if len(h1) != 8 {
		t.Errorf("len(shortHash) = %d, want 8", len(h1))
	}
	if h1 == h2 {
		t.Errorf("expected different hashes for different inputs, both got %q", h1)
	}
	if h1 != shortHash("/home/user/project-a") {
		t.Error("shortHash is not deterministic")
	}
}
