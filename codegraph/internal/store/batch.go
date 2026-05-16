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

		// 2. Clear old symbols for this file
		_, err = tx.Exec(`DELETE FROM symbols WHERE file_id = ?`, fileID)
		if err != nil {
			return err
		}

		// 3. Insert symbols with qualified names
		// Build in-memory name → qualified_name map for edge resolution.
		nameToQN := make(map[string]string, len(symbols))

		if len(symbols) > 0 {
			stmt, err := tx.Prepare(`
				INSERT OR IGNORE INTO symbols(file_id, name, kind, line, start_line, start_col, end_line, end_col, qualified_name, parent_name)
				VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`)
			if err != nil {
				return err
			}

			for _, s := range symbols {
				qn := BuildQualifiedName(path, s.ParentName, s.Name)
				_, err = stmt.Exec(fileID, s.Name, string(s.Kind), s.Line,
					s.Range.StartLine, s.Range.StartCol, s.Range.EndLine, s.Range.EndCol,
					qn, s.ParentName)
				if err != nil {
					stmt.Close()
					return err
				}
				nameToQN[s.Name] = qn
			}
			stmt.Close()
		}

		// 3.5. Fetch inserted symbol IDs for in-memory edge resolution
		// This replaces the slow per-edge SELECT lookups
		symbolIDs := make(map[string]int64, len(symbols))
		if len(symbols) > 0 {
			rows, err := tx.Query(`SELECT id, name FROM symbols WHERE file_id = ?`, fileID)
			if err != nil {
				return err
			}
			for rows.Next() {
				var id int64
				var name string
				if err := rows.Scan(&id, &name); err == nil {
					symbolIDs[name] = id
				}
			}
			rows.Close()
		}

		// 4. Insert call edges with qualified names where available
		if len(calls) > 0 {
			stmt, err := tx.Prepare(`
				INSERT INTO edges(from_symbol, to_symbol, type, source_qualified, target_qualified, kind)
				VALUES (?, ?, 'CALLS', ?, ?, 'CALLS')
			`)
			if err != nil {
				return err
			}
			defer stmt.Close()

			for _, c := range calls {
				srcID, ok := symbolIDs[c.Caller]
				if !ok {
					continue // source symbol not in this file (should not happen for valid parses)
				}

				tgtID := symbolIDs[c.Callee] // 0 if not found in this file

				// Resolve source qualified name from the in-memory map (always in this file)
				srcQN := nameToQN[c.Caller]
				if srcQN == "" {
					srcQN = c.Caller // bare fallback — will be resolved by ResolveBareEdges
				}

				// Try to resolve target qualified name from same file first
				tgtQN := nameToQN[c.Callee]
				if tgtQN == "" {
					tgtQN = c.Callee // bare fallback — will be resolved by ResolveBareEdges
				}

				_, err = stmt.Exec(srcID, tgtID, srcQN, tgtQN)
				if err != nil {
					continue
				}
			}
		}

		return nil
	})
}

