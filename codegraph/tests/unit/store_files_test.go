package unit

import (
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

func TestStoreFiles_UpsertInsertsThenUpdates(t *testing.T) {
	testutil.StoreWorkspace(t)

	mustUpsertFile(t, "main.go", "go", "hash1")
	if h, err := store.GetFileHash("main.go"); err != nil || h != "hash1" {
		t.Fatalf("GetFileHash after insert = %q, %v; want hash1", h, err)
	}

	mustUpsertFile(t, "main.go", "go", "hash2")
	if h, _ := store.GetFileHash("main.go"); h != "hash2" {
		t.Errorf("GetFileHash after upsert = %q; want hash2", h)
	}

	paths, err := store.GetIndexedPaths()
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 {
		t.Errorf("upsert should not duplicate rows, got paths %v", paths)
	}
}

func TestStoreFiles_GetFileHashUnknownReturnsEmpty(t *testing.T) {
	testutil.StoreWorkspace(t)

	h, err := store.GetFileHash("nope.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h != "" {
		t.Errorf("expected empty hash for unknown file, got %q", h)
	}
}

func TestStoreFiles_ListFilesOrderedByLanguageThenPath(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "z.py", "python", "h")
	mustUpsertFile(t, "b.go", "go", "h")
	mustUpsertFile(t, "a.go", "go", "h")

	files, err := store.ListFiles()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a.go", "b.go", "z.py"}
	if len(files) != len(want) {
		t.Fatalf("got %d files, want %d", len(files), len(want))
	}
	for i, f := range files {
		if f.Path != want[i] {
			t.Errorf("position %d: got %s, want %s", i, f.Path, want[i])
		}
	}
	if files[0].Language != "go" || files[2].Language != "python" {
		t.Errorf("unexpected languages: %+v", files)
	}
}

func TestStoreFiles_GetIndexedPathsEmpty(t *testing.T) {
	testutil.StoreWorkspace(t)

	paths, err := store.GetIndexedPaths()
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 0 {
		t.Errorf("expected no paths, got %v", paths)
	}
}

func TestStoreFiles_DeleteFileRemovesSymbolsAndTouchingEdges(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "a.go", "go", "h")
	mustUpsertFile(t, "b.go", "go", "h")
	_ = store.InsertSymbol("a.go", "A", "function", 1, 1, 0, 1, 0, "a.go::A", "")
	_ = store.InsertSymbol("b.go", "B", "function", 1, 1, 0, 1, 0, "b.go::B", "")
	_ = store.InsertSymbol("b.go", "C", "function", 2, 2, 0, 2, 0, "b.go::C", "")
	if err := store.InsertCallEdge("A", "B"); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertCallEdge("C", "A"); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertCallEdge("C", "B"); err != nil {
		t.Fatal(err)
	}

	if err := store.DeleteFile("a.go"); err != nil {
		t.Fatalf("DeleteFile: %v", err)
	}

	paths, _ := store.GetIndexedPaths()
	if len(paths) != 1 || paths[0] != "b.go" {
		t.Errorf("expected only b.go to remain, got %v", paths)
	}
	syms, _ := store.ListSymbols()
	for _, s := range syms {
		if s.Name == "A" {
			t.Errorf("symbol A should have been deleted")
		}
	}
	// Edge A->B and C->A touch the deleted file; C->B must survive.
	edges, _ := store.GetAllEdges()
	if len(edges) != 1 || edges[0] != [2]string{"C", "B"} {
		t.Errorf("expected only C->B edge to remain, got %v", edges)
	}
}

func TestStoreFiles_DeleteUnknownFileIsNoop(t *testing.T) {
	testutil.StoreWorkspace(t)
	if err := store.DeleteFile("ghost.go"); err != nil {
		t.Fatalf("DeleteFile on unknown path: %v", err)
	}
}

func TestStoreFiles_GetFileSymbolCountsOrderedDesc(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "small.go", "go", "h")
	mustUpsertFile(t, "big.go", "go", "h")
	mustUpsertFile(t, "empty.go", "go", "h")
	_ = store.InsertSymbol("small.go", "S", "function", 1, 1, 0, 1, 0, "small.go::S", "")
	for i, n := range []string{"B1", "B2", "B3"} {
		_ = store.InsertSymbol("big.go", n, "function", i+1, i+1, 0, i+1, 0, "big.go::"+n, "")
	}

	counts, err := store.GetFileSymbolCounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(counts) != 3 {
		t.Fatalf("expected 3 files, got %d", len(counts))
	}
	if counts[0].Path != "big.go" || counts[0].SymbolCount != 3 {
		t.Errorf("first entry = %+v; want big.go with 3", counts[0])
	}
	if counts[2].Path != "empty.go" || counts[2].SymbolCount != 0 {
		t.Errorf("last entry = %+v; want empty.go with 0 (LEFT JOIN)", counts[2])
	}
}
