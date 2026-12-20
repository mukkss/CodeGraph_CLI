package unit

import (
	"database/sql"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
	_ "modernc.org/sqlite"
)

func TestStore_InitAndSymbols(t *testing.T) {
	dbPath := testutil.TempDB(t)

	// 1. Initialize schema
	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}

	// 2. Open a direct connection for testing (since store.DB() uses sync.Once and config)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// 3. Test File Insertion
	_, err = db.Exec("INSERT INTO files (path, language, hash) VALUES (?, ?, ?)", "main.go", "go", "abc")
	if err != nil {
		t.Fatalf("failed to insert file: %v", err)
	}

	// 4. Test Symbol Insertion (using a raw query since store.InsertSymbol depends on store.DB())
	// NOTE: In a real project, we'd refactor store to accept a DB handle or interface for better testability.
	// For now, we validate the schema and manual queries.
	_, err = db.Exec(`
		INSERT INTO symbols(file_id, name, kind, line)
		SELECT id, ?, ?, ? FROM files WHERE path = ?
	`, "main", "function", 10, "main.go")
	if err != nil {
		t.Fatalf("failed to insert symbol: %v", err)
	}

	// Verify
	var name string
	err = db.QueryRow("SELECT name FROM symbols WHERE file_id = (SELECT id FROM files WHERE path = ?)", "main.go").Scan(&name)
	if err != nil {
		t.Fatal(err)
	}
	if name != "main" {
		t.Errorf("expected symbol name 'main', got %q", name)
	}
}

func TestStore_EdgeSchema(t *testing.T) {
	dbPath := testutil.TempDB(t)
	store.InitDB(dbPath)

	db, _ := sql.Open("sqlite", dbPath)
	defer db.Close()

	// Verify edges table exists and has correct columns
	_, err := db.Exec("INSERT INTO edges (from_symbol, to_symbol, type) VALUES (1, 2, 'CALLS')")
	if err != nil {
		t.Errorf("edges table schema mismatch: %v", err)
	}
}
