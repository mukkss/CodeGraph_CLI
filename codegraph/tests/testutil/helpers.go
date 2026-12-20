package testutil

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// StoreWorkspace chdirs into a fresh temp directory, creates the default
// .codegraph/config.yaml, initializes the graph schema and resets the store
// singleton so store.DB() opens the new database. The working directory is
// restored and the connection closed on cleanup.
//
// The store package uses process-wide state, so tests using this helper must
// not call t.Parallel.
func StoreWorkspace(t *testing.T) {
	t.Helper()

	orig, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() {
		store.Reset()
		os.Chdir(orig)
	})

	store.Reset()
	if _, err := config.CreateDefault(); err != nil {
		t.Fatalf("create config: %v", err)
	}
	if err := store.InitDB(config.DBPath()); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	store.Reset()
}

// TempDB creates a temporary directory and returns a path for a test SQLite database.
// It uses t.Cleanup to automatically remove the directory after the test.
func TempDB(t *testing.T) string {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "codegraph-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	t.Cleanup(func() {
		os.RemoveAll(tmpDir)
	})

	return filepath.Join(tmpDir, "test.db")
}

// GetFixturePath returns the absolute path to a file in the tests/testdata directory.
func GetFixturePath(t *testing.T, filename string) string {
	t.Helper()

	// Get the directory of this source file (helpers.go)
	_, callerFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to get caller info")
	}

	// helpers.go is in codegraph/tests/testutil/
	// fixtures is in codegraph/tests/testdata/
	baseDir := filepath.Dir(callerFile)
	path := filepath.Join(baseDir, "..", "testdata", filename)

	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("failed to get absolute path for fixture %s: %v", filename, err)
	}

	if _, err := os.Stat(abs); os.IsNotExist(err) {
		t.Fatalf("fixture not found: %s", abs)
	}

	return abs
}

// RequireOllama skips the calling test unless a local Ollama server accepts
// TCP connections on localhost:11434 (checked with a ~1s timeout). Tests that
// need real embeddings call this first so CI runners without Ollama skip
// instead of failing.
func RequireOllama(t *testing.T) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", "localhost:11434", time.Second)
	if err != nil {
		t.Skip("Ollama not reachable; skipping")
	}
	conn.Close()
}
