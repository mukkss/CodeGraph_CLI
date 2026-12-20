package store

import (
	"database/sql"
	"fmt"
	"os"
	"sync"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	_ "modernc.org/sqlite"
)

var (
	db   *sql.DB
	once sync.Once
)

// pragmas applied to every live connection for maximum write throughput.
const applyPragmas = `
PRAGMA journal_mode = WAL;
PRAGMA synchronous  = NORMAL;
PRAGMA temp_store   = MEMORY;
PRAGMA cache_size   = -20000;
`

// Reset closes the current database connection and resets the singleton.
// Primarily used for testing.
func Reset() {
	if db != nil {
		db.Close()
		db = nil
	}
	once = sync.Once{}
}

func DB() (*sql.DB, error) {
	var err error

	once.Do(func() {
		cfg, e := config.Load()
		if e != nil {
			err = e
			return
		}

		db, err = sql.Open("sqlite", cfg.DBPath)
		if err != nil {
			return
		}

		db.SetMaxOpenConns(1)

		// Apply performance pragmas to every new connection.
		if _, e := db.Exec(applyPragmas); e != nil {
			err = e
			db.Close()
			db = nil
		}
	})

	return db, err
}

func WithTx(fn func(*sql.Tx) error) error {
	db, err := DB()
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func InitDB(path string) error {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Apply pragmas before creating schema.
	if _, err := conn.Exec(applyPragmas); err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		path TEXT UNIQUE,
		language TEXT,
		hash TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS symbols (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		file_id INTEGER,
		name TEXT,
		kind TEXT,
		line INTEGER,
		start_line INTEGER,
		start_col INTEGER,
		end_line INTEGER,
		end_col INTEGER,
		qualified_name TEXT DEFAULT '',
		parent_name TEXT DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS edges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		from_symbol INTEGER,
		to_symbol INTEGER,
		type TEXT,
		source_qualified TEXT DEFAULT '',
		target_qualified TEXT DEFAULT '',
		kind TEXT DEFAULT 'CALLS'
	);

	CREATE TABLE IF NOT EXISTS snapshots (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		file_count INTEGER,
		symbol_count INTEGER,
		edge_count INTEGER,
		god_file_count INTEGER,
		cycle_count INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS embeddings (
		qualified_name TEXT PRIMARY KEY,
		node_kind      TEXT,
		file_path      TEXT,
		content_hash   TEXT,
		model_name     TEXT,
		dimension      INTEGER,
		vector         BLOB,
		updated_at     DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- Performance indexes for search and graph traversal
	CREATE INDEX IF NOT EXISTS idx_symbols_name    ON symbols(name);
	CREATE INDEX IF NOT EXISTS idx_files_path      ON files(path);
	CREATE INDEX IF NOT EXISTS idx_edges_src       ON edges(from_symbol);
	CREATE INDEX IF NOT EXISTS idx_edges_dst       ON edges(to_symbol);
	`

	if _, err = conn.Exec(schema); err != nil {
		return err
	}

	// Idempotent migration: add columns if they don't exist on older databases.
	// SQLite doesn't support IF NOT EXISTS for ALTER TABLE ADD COLUMN,
	// so we check via PRAGMA table_info and skip if column already present.
	migrations := []struct {
		table  string
		column string
		ddl    string
	}{
		{"symbols", "qualified_name", "ALTER TABLE symbols ADD COLUMN qualified_name TEXT DEFAULT ''"},
		{"symbols", "parent_name", "ALTER TABLE symbols ADD COLUMN parent_name TEXT DEFAULT ''"},
		{"edges", "source_qualified", "ALTER TABLE edges ADD COLUMN source_qualified TEXT DEFAULT ''"},
		{"edges", "target_qualified", "ALTER TABLE edges ADD COLUMN target_qualified TEXT DEFAULT ''"},
		{"edges", "kind", "ALTER TABLE edges ADD COLUMN kind TEXT DEFAULT 'CALLS'"},
	}

	for _, m := range migrations {
		if !hasColumn(conn, m.table, m.column) {
			if _, err := conn.Exec(m.ddl); err != nil {
				return fmt.Errorf("migration failed (%s.%s): %w", m.table, m.column, err)
			}
		}
	}

	// Qualified-name indexes reference columns that legacy databases only gain
	// through the migrations above, so they must be created after them.
	qnIndexes := `
	-- Qualified name indexes (Phase 13: graph correctness)
	CREATE UNIQUE INDEX IF NOT EXISTS idx_symbols_qn     ON symbols(qualified_name)
		WHERE qualified_name != '';
	CREATE INDEX IF NOT EXISTS idx_symbols_file_id        ON symbols(file_id);
	CREATE INDEX IF NOT EXISTS idx_edges_src_qual         ON edges(source_qualified);
	CREATE INDEX IF NOT EXISTS idx_edges_dst_qual         ON edges(target_qualified);
	CREATE INDEX IF NOT EXISTS idx_edges_target_kind      ON edges(target_qualified, kind);
	CREATE INDEX IF NOT EXISTS idx_edges_source_kind      ON edges(source_qualified, kind);
	`
	if _, err = conn.Exec(qnIndexes); err != nil {
		return fmt.Errorf("creating qualified name indexes: %w", err)
	}

	// Create FTS5 virtual table for porter-stemmed search (Phase 12).
	// The IF NOT EXISTS check is done via sqlite_master to avoid errors on re-init.
	var ftsExists int
	conn.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='symbols_fts'`).Scan(&ftsExists)
	if ftsExists == 0 {
		_, err = conn.Exec(`
			CREATE VIRTUAL TABLE symbols_fts USING fts5(
				name, qualified_name,
				content='symbols',
				content_rowid='rowid',
				tokenize='porter unicode61'
			)
		`)
		if err != nil {
			// FTS5 may not be available in all SQLite builds — log but don't fail.
			// Search will fall back to LIKE queries.
			fmt.Fprintf(os.Stderr, "warning: FTS5 not available, falling back to LIKE search: %v\n", err)
		}
	}

	return nil
}

// hasColumn checks whether a column exists in a table using PRAGMA table_info.
func hasColumn(conn *sql.DB, table, column string) bool {
	rows, err := conn.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, typ string
		var notNull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			continue
		}
		if name == column {
			return true
		}
	}
	return false
}
