package store

import (
	"database/sql"
	"sync"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	_ "modernc.org/sqlite"
)

var (
	db   *sql.DB
	once sync.Once
)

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
		end_col INTEGER
	);

	CREATE TABLE IF NOT EXISTS edges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		from_symbol INTEGER,
		to_symbol INTEGER,
		type TEXT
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
	`

	_, err = conn.Exec(schema)
	return err
}