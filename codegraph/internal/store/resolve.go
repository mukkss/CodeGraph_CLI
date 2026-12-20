package store

import (
	"database/sql"
	"fmt"
	"strings"
)

// ResolveBareEdges resolves edges that have bare (non-qualified) target names
// to their fully qualified forms. This is the post-build pass that fixes
// cross-file edge resolution (adapted from CRG's resolve_bare_call_targets).
//
// A "bare" edge is one where target_qualified does NOT contain "::", meaning
// it was stored as a raw callee name without file context.
//
// Resolution priority:
//  1. Unique name: if only 1 symbol in the DB has that name → resolve directly
//  2. Same-file preference: prefer symbols in the same file as the caller
//  3. Import-based: prefer symbols whose file is imported by the caller's file
//  4. Same-package: prefer symbols in the same directory (Go package)
//  5. Ambiguous: skip — don't create wrong edges
//
// Returns the number of edges resolved.
func ResolveBareEdges() (int, error) {
	db, err := DB()
	if err != nil {
		return 0, err
	}

	// 1. Build name → []qualified_name lookup from symbols table
	nameToQN := make(map[string][]string)
	qnToFile := make(map[string]string) // qualified_name → file_path
	qnToID := make(map[string]int64)    // qualified_name → symbols.id

	rows, err := db.Query(`
		SELECT s.id, s.name, s.qualified_name, f.path
		FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE s.qualified_name != ''
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to load symbol map: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var name, qn, filePath string
		if err := rows.Scan(&id, &name, &qn, &filePath); err != nil {
			continue
		}
		nameToQN[name] = append(nameToQN[name], qn)
		qnToFile[qn] = filePath
		qnToID[qn] = id
	}
	rows.Close()

	// 2. Find bare edges (target_qualified has no "::")
	bareRows, err := db.Query(`
		SELECT e.id, e.source_qualified, e.target_qualified
		FROM edges e
		WHERE e.target_qualified NOT LIKE '%::%'
		  AND e.target_qualified != ''
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to query bare edges: %w", err)
	}
	defer bareRows.Close()

	type bareEdge struct {
		id              int64
		sourceQualified string
		targetBare      string
	}

	var edges []bareEdge
	for bareRows.Next() {
		var e bareEdge
		if err := bareRows.Scan(&e.id, &e.sourceQualified, &e.targetBare); err != nil {
			continue
		}
		edges = append(edges, e)
	}
	bareRows.Close()

	if len(edges) == 0 {
		return 0, nil
	}

	// 3. Resolve each bare edge
	resolved := 0
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Set to_symbol together with target_qualified: the caller/callee queries
	// join on to_symbol, so a resolved cross-file edge must carry the id too.
	stmt, err := tx.Prepare(`UPDATE edges SET target_qualified = ?, to_symbol = ? WHERE id = ?`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	for _, e := range edges {
		candidates := nameToQN[e.targetBare]
		if len(candidates) == 0 {
			continue // no symbol with that name exists
		}

		var resolvedQN string

		if len(candidates) == 1 {
			// Unique name — resolve directly
			resolvedQN = candidates[0]
		} else {
			// Disambiguate: prefer symbol in same file as source
			sourceFile := extractFileFromQN(e.sourceQualified)
			resolvedQN = disambiguate(candidates, sourceFile, qnToFile)
		}

		if resolvedQN != "" {
			if _, err := stmt.Exec(resolvedQN, qnToID[resolvedQN], e.id); err != nil {
				continue
			}
			resolved++
		}
	}

	// 4. Also resolve bare source_qualified edges
	bareSrcRows, err := tx.Query(`
		SELECT e.id, e.source_qualified
		FROM edges e
		WHERE e.source_qualified NOT LIKE '%::%'
		  AND e.source_qualified != ''
	`)
	if err == nil {
		defer bareSrcRows.Close()

		var srcEdges []struct {
			id      int64
			srcBare string
		}
		for bareSrcRows.Next() {
			var id int64
			var srcBare string
			if err := bareSrcRows.Scan(&id, &srcBare); err != nil {
				continue
			}
			srcEdges = append(srcEdges, struct {
				id      int64
				srcBare string
			}{id, srcBare})
		}
		bareSrcRows.Close()

		srcStmt, err := tx.Prepare(`UPDATE edges SET source_qualified = ? WHERE id = ?`)
		if err == nil {
			defer srcStmt.Close()
			for _, e := range srcEdges {
				candidates := nameToQN[e.srcBare]
				if len(candidates) == 1 {
					if _, err := srcStmt.Exec(candidates[0], e.id); err != nil {
						continue
					}
					resolved++
				}
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("failed to commit edge resolution: %w", err)
	}

	// 5. Rebuild FTS5 index after all changes
	RebuildFTS()

	// Validation Step: log the resolution count
	if resolved > 0 {
		fmt.Printf("[Impact Analysis] Resolved %d cross-file edges\n", resolved)
	}

	return resolved, nil
}

// extractFileFromQN extracts the file path from a qualified name.
// "path/to/file.go::Struct.Method" → "path/to/file.go"
func extractFileFromQN(qn string) string {
	idx := strings.Index(qn, "::")
	if idx < 0 {
		return ""
	}
	return qn[:idx]
}

// disambiguate picks the best candidate qualified name for a bare callee,
// preferring symbols in the same file, then same directory (package).
func disambiguate(candidates []string, sourceFile string, qnToFile map[string]string) string {
	// Priority 1: same file as caller
	for _, c := range candidates {
		if qnToFile[c] == sourceFile {
			return c
		}
	}

	// Priority 2: same directory (Go package convention)
	if sourceFile != "" {
		sourceDir := dirOf(sourceFile)
		for _, c := range candidates {
			cf := qnToFile[c]
			if cf != "" && dirOf(cf) == sourceDir {
				return c
			}
		}
	}

	// Ambiguous — don't resolve to avoid wrong edges
	return ""
}

// dirOf returns the directory portion of a file path.
func dirOf(path string) string {
	idx := strings.LastIndex(path, "/")
	if idx < 0 {
		return "."
	}
	return path[:idx]
}

// RebuildFTS rebuilds the FTS5 virtual table index.
// Safe to call even if FTS5 doesn't exist — errors are silently ignored.
func RebuildFTS() {
	db, err := DB()
	if err != nil {
		return
	}

	// Check if FTS5 table exists
	var exists int
	db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='symbols_fts'`).Scan(&exists)
	if exists == 0 {
		return
	}

	db.Exec(`INSERT INTO symbols_fts(symbols_fts) VALUES('rebuild')`)
}

// GetStats returns aggregate statistics about the graph database.
func GetStats() (files, symbols, edges int, err error) {
	db, err := DB()
	if err != nil {
		return 0, 0, 0, err
	}

	db.QueryRow(`SELECT COUNT(*) FROM files`).Scan(&files)
	db.QueryRow(`SELECT COUNT(*) FROM symbols`).Scan(&symbols)
	db.QueryRow(`SELECT COUNT(*) FROM edges`).Scan(&edges)
	return files, symbols, edges, nil
}

// GetTransitiveCallersQN uses a recursive CTE with qualified names for
// caller-direction impact analysis. This replaces the old BFS-by-bare-name approach.
func GetTransitiveCallersQN(qualifiedName string, maxDepth int) ([]string, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	if maxDepth <= 0 {
		maxDepth = 2
	}

	// Validate seed symbol exists to avoid silent failures
	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM symbols WHERE qualified_name = ?`, qualifiedName).Scan(&count)
	if err != nil || count == 0 {
		return nil, nil // Seed symbol does not exist
	}

	// Recursive CTE over reverse (caller) edges only: from the seed, follow
	// edges whose target is the current node back to their source.
	rows, err := db.Query(`
		WITH RECURSIVE impacted(qn, depth) AS (
			SELECT ?, 0
			UNION
			SELECT e.source_qualified, i.depth + 1
			FROM impacted i
			JOIN edges e ON e.target_qualified = i.qn
			WHERE i.depth < ? AND e.source_qualified != ''
		)
		SELECT DISTINCT qn FROM impacted WHERE qn != ? LIMIT 500
	`, qualifiedName, maxDepth, qualifiedName)
	if err != nil {
		// Fallback: if recursive CTE fails (e.g., old SQLite), return empty
		if isCTEError(err) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var qn string
		if err := rows.Scan(&qn); err != nil {
			continue
		}
		result = append(result, qn)
	}
	return result, nil
}

// isCTEError checks if an error is due to recursive CTE not being supported.
func isCTEError(err error) bool {
	return strings.Contains(err.Error(), "recursive") || strings.Contains(err.Error(), "WITH")
}

// unused import guard for database/sql
var _ = sql.ErrNoRows
