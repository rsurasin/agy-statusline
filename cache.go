package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

var debugMode = os.Getenv("AGY_STATUSLINE_DEBUG") != ""

// debugf logs to stderr only when AGY_STATUSLINE_DEBUG is set.
func debugf(format string, args ...any) {
	if debugMode {
		fmt.Fprintf(os.Stderr, "agy-statusline: "+format+"\n", args...)
	}
}

// shortHash returns the first 8 hex characters of the SHA-256 of s.
// Used to give each unique key (e.g. CWD) its own cache file.
func shortHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:8]
}

// cacheDir is the directory for all statusline temp/cache files.
// It is a var so tests can override it with t.TempDir().
var cacheDir = "/tmp/agy-statusline"

// ensureCacheDir creates the cache directory if it doesn't exist.
func ensureCacheDir() {
	_ = os.MkdirAll(cacheDir, 0755)
}

// atomicWriteFile writes data to path atomically via a temp file + rename.
func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
