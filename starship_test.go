package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func skipWithoutStarship(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("starship"); err != nil {
		t.Skip("starship not installed")
	}
}

func TestHasStarship(t *testing.T) {
	_ = hasStarship()
}

func TestStarshipModule(t *testing.T) {
	skipWithoutStarship(t)

	origCacheDir := cacheDir
	cacheDir = t.TempDir()
	defer func() { cacheDir = origCacheDir }()
	ensureCacheDir()

	t.Run("directory in git repo", func(t *testing.T) {
		dir := initTestRepo(t)
		out := starshipModule("directory", dir)
		if out == "" {
			t.Error("starshipModule(directory) returned empty for git repo")
		}
	})

	t.Run("git_branch in git repo", func(t *testing.T) {
		dir := initTestRepo(t)
		out := starshipModule("git_branch", dir)
		if out == "" {
			t.Error("starshipModule(git_branch) returned empty for git repo")
		}
	})

	t.Run("git_branch in non-git dir", func(t *testing.T) {
		dir := t.TempDir()
		out := starshipModule("git_branch", dir)
		if out != "" {
			t.Errorf("starshipModule(git_branch, non-git) = %q, want empty", out)
		}
	})

	t.Run("empty cwd", func(t *testing.T) {
		out := starshipModule("directory", "")
		if out != "" {
			t.Errorf("starshipModule(directory, \"\") = %q, want empty", out)
		}
	})
}

func TestStarshipSegment(t *testing.T) {
	skipWithoutStarship(t)

	origCacheDir := cacheDir
	cacheDir = t.TempDir()
	defer func() { cacheDir = origCacheDir }()
	ensureCacheDir()

	dir := initTestRepo(t)

	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hello\nworld\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got := starshipSegment(dir)
	plain := stripANSI(got)

	if !strings.Contains(plain, "+1") {
		t.Errorf("starshipSegment() = %q, want to contain +1 diff stats", plain)
	}
}

func TestStarshipSegmentNonGit(t *testing.T) {
	skipWithoutStarship(t)

	origCacheDir := cacheDir
	cacheDir = t.TempDir()
	defer func() { cacheDir = origCacheDir }()
	ensureCacheDir()

	dir := t.TempDir()
	_ = starshipSegment(dir)
}

func TestStarshipModuleCaching(t *testing.T) {
	skipWithoutStarship(t)

	origCacheDir := cacheDir
	cacheDir = t.TempDir()
	defer func() { cacheDir = origCacheDir }()
	ensureCacheDir()

	dir := initTestRepo(t)
	_ = starshipModule("directory", dir)

	matches, _ := filepath.Glob(filepath.Join(cacheDir, "starship-directory-*.json"))
	if len(matches) == 0 {
		t.Error("cache file was not created")
	}
}
