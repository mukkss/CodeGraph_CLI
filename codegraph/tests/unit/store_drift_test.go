package unit

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

func TestStoreDrift_GetLastSnapshotEmptyReturnsNoRows(t *testing.T) {
	testutil.StoreWorkspace(t)

	_, _, _, _, _, _, err := store.GetLastSnapshot()
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("GetLastSnapshot on empty table err = %v; want sql.ErrNoRows", err)
	}
}

func TestStoreDrift_SaveAndGetLastSnapshot(t *testing.T) {
	testutil.StoreWorkspace(t)

	if err := store.SaveSnapshot(10, 100, 200, 1, 0); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	if err := store.SaveSnapshot(12, 130, 260, 2, 3); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	f, s, e, g, c, created, err := store.GetLastSnapshot()
	if err != nil {
		t.Fatalf("GetLastSnapshot: %v", err)
	}
	if f != 12 || s != 130 || e != 260 || g != 2 || c != 3 {
		t.Errorf("latest snapshot = %d,%d,%d,%d,%d; want the second save 12,130,260,2,3", f, s, e, g, c)
	}
	if created == "" {
		t.Error("created_at should be populated by default")
	}
}

func TestStoreDrift_SnapshotsIndependentOfGraphTables(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "a.go", "go", "h")

	if err := store.SaveSnapshot(1, 0, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	// Graph mutations must not change the stored snapshot.
	_ = store.InsertSymbol("a.go", "A", "function", 1, 1, 0, 1, 0, "a.go::A", "")

	f, s, _, _, _, _, err := store.GetLastSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if f != 1 || s != 0 {
		t.Errorf("snapshot changed after graph write: files=%d symbols=%d", f, s)
	}
}
