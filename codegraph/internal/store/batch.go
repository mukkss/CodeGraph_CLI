package store

import (
	"database/sql"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
)

// SaveFileResults updates a file's metadata and its symbols/edges in a single transaction.
func SaveFileResults(path, lang, hash string, symbols []parser.Symbol, calls []parser.Call) error {
	return WithTx(func(tx *sql.Tx) error {
		// 1. Upsert file
		_, err := tx.Exec(`
			INSERT INTO files(path, language, hash, updated_at)
			VALUES(?, ?, ?, CURRENT_TIMESTAMP)
			ON CONFLICT(path) DO UPDATE SET
				language = excluded.language,
				hash = excluded.hash,
				updated_at = CURRENT_TIMESTAMP
		`, path, lang, hash)
		if err != nil {
			return err
		}

		// Get file ID
		var fileID int64
		err = tx.QueryRow(`SELECT id FROM files WHERE path = ?`, path).Scan(&fileID)
		if err != nil {
			return err
		}

		// 2. Clear old symbols
		_, err = tx.Exec(`DELETE FROM symbols WHERE file_id = ?`, fileID)
		if err != nil {
			return err
		}

		// 3. Insert symbols
		if len(symbols) > 0 {
			stmt, err := tx.Prepare(`
				INSERT INTO symbols(file_id, name, kind, line, start_line, start_col, end_line, end_col)
				VALUES(?, ?, ?, ?, ?, ?, ?, ?)
			`)
			if err != nil {
				return err
			}
			defer stmt.Close()

			for _, s := range symbols {
				_, err = stmt.Exec(fileID, s.Name, string(s.Kind), s.Line,
					s.Range.StartLine, s.Range.StartCol, s.Range.EndLine, s.Range.EndCol)
				if err != nil {
					return err
				}
			}
		}

		// 4. Insert calls
		if len(calls) > 0 {
			stmt, err := tx.Prepare(`
				INSERT INTO edges(from_symbol, to_symbol, type)
				SELECT a.id, b.id, 'CALLS'
				FROM symbols a, symbols b
				WHERE a.name = ? AND b.name = ?
				LIMIT 1
			`)
			if err != nil {
				return err
			}
			defer stmt.Close()

			for _, c := range calls {
				_, err = stmt.Exec(c.Caller, c.Callee)
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
}
