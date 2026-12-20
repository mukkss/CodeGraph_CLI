package unit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// openGraphFixture chdirs into a fresh temp repo with an empty graph DB.
// The store singleton is reset on cleanup so later tests start clean.
func openGraphFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		store.Reset()
		_ = os.Chdir(orig)
	})

	store.Reset()
	if _, err := config.CreateDefault(); err != nil {
		t.Fatalf("CreateDefault: %v", err)
	}
	if err := store.InitDB(config.DBPath()); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	return dir
}

// fixtureFile describes one indexed source file.
type fixtureFile struct {
	Path    string
	Lang    string
	Content string // optional; written to disk for raw reads
	Symbols []parser.Symbol
	Calls   []parser.Call
}

// sym builds a top-level function symbol spanning three lines from line.
func fixSym(path, name string, line int) parser.Symbol {
	return parser.Symbol{
		Name:  name,
		Kind:  parser.KindFunction,
		Line:  line,
		File:  path,
		Range: parser.Range{StartLine: line, EndLine: line + 2},
	}
}

// call builds a call from caller to callee made inside path.
func call(path, caller, callee string) parser.Call {
	return parser.Call{Caller: caller, Callee: callee, File: path}
}

// indexFixtures writes optional file contents to disk, saves symbols and calls
// into the open graph DB, then resolves bare edges and rebuilds FTS, mirroring
// the build pipeline.
func indexFixtures(t *testing.T, files []fixtureFile) {
	t.Helper()
	for _, f := range files {
		if f.Content != "" {
			if err := os.MkdirAll(filepath.Dir(f.Path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(f.Path, []byte(f.Content), 0644); err != nil {
				t.Fatal(err)
			}
		}
		if err := store.SaveFileResults(f.Path, f.Lang, "hash-"+f.Path, f.Symbols, f.Calls); err != nil {
			t.Fatalf("SaveFileResults(%s): %v", f.Path, err)
		}
	}
	if _, err := store.ResolveBareEdges(); err != nil {
		t.Fatalf("ResolveBareEdges: %v", err)
	}
	store.RebuildFTS()
}
