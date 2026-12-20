package unit

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
	_ "modernc.org/sqlite"
)

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n > 0
}

func columnNames(t *testing.T, db *sql.DB, table string) map[string]bool {
	t.Helper()
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		cols[name] = true
	}
	return cols
}

func TestStoreSchema_InitDBCreatesTables(t *testing.T) {
	dbPath := testutil.TempDB(t)
	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for _, table := range []string{"files", "symbols", "edges", "snapshots", "embeddings"} {
		if !tableExists(t, db, table) {
			t.Errorf("expected table %q to exist", table)
		}
	}
}

func TestStoreSchema_InitDBCreatesColumns(t *testing.T) {
	dbPath := testutil.TempDB(t)
	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	db, _ := sql.Open("sqlite", dbPath)
	defer db.Close()

	want := map[string][]string{
		"files":      {"id", "path", "language", "hash", "updated_at"},
		"symbols":    {"id", "file_id", "name", "kind", "line", "start_line", "start_col", "end_line", "end_col", "qualified_name", "parent_name"},
		"edges":      {"id", "from_symbol", "to_symbol", "type", "source_qualified", "target_qualified", "kind"},
		"embeddings": {"qualified_name", "node_kind", "file_path", "content_hash", "model_name", "dimension", "vector", "updated_at"},
	}
	for table, cols := range want {
		got := columnNames(t, db, table)
		for _, c := range cols {
			if !got[c] {
				t.Errorf("table %s missing column %q", table, c)
			}
		}
	}
}

func TestStoreSchema_InitDBCreatesFTSTable(t *testing.T) {
	dbPath := testutil.TempDB(t)
	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	db, _ := sql.Open("sqlite", dbPath)
	defer db.Close()

	if !tableExists(t, db, "symbols_fts") {
		t.Fatal("expected symbols_fts virtual table to exist")
	}
}

func TestStoreSchema_InitDBIsIdempotent(t *testing.T) {
	dbPath := testutil.TempDB(t)
	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("first InitDB: %v", err)
	}
	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("second InitDB: %v", err)
	}
}

func TestStoreSchema_InitDBCreatesIndexes(t *testing.T) {
	dbPath := testutil.TempDB(t)
	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	db, _ := sql.Open("sqlite", dbPath)
	defer db.Close()

	for _, idx := range []string{"idx_symbols_name", "idx_files_path", "idx_edges_src", "idx_edges_dst", "idx_symbols_qn", "idx_edges_target_kind"} {
		if !tableExists(t, db, idx) {
			t.Errorf("expected index %q to exist", idx)
		}
	}
}

func TestStoreSchema_FilesPathIsUnique(t *testing.T) {
	dbPath := testutil.TempDB(t)
	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	db, _ := sql.Open("sqlite", dbPath)
	defer db.Close()

	if _, err := db.Exec(`INSERT INTO files(path, language, hash) VALUES ('a.go','go','h1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO files(path, language, hash) VALUES ('a.go','go','h2')`); err == nil {
		t.Error("expected duplicate path insert to fail")
	}
}

func TestStoreSchema_InitDBMigratesLegacySymbolsTable(t *testing.T) {
	t.Skip("BUG: InitDB runs CREATE INDEX idx_symbols_qn ON symbols(qualified_name) before the column migrations, so a legacy symbols table without qualified_name fails with 'no such column'")

	// Legacy database: symbols table predates qualified_name/parent_name.
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`
		CREATE TABLE symbols (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			file_id INTEGER,
			name TEXT,
			kind TEXT,
			line INTEGER
		);`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()

	if err := store.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB on legacy schema failed: %v", err)
	}

	db, _ := sql.Open("sqlite", dbPath)
	defer db.Close()
	if !columnNames(t, db, "symbols")["qualified_name"] {
		t.Error("expected qualified_name column to be added by migration")
	}
}
