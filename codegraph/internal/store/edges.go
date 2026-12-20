package store

import "strings"

func ClearEdges() error {
	db, err := DB()
	if err != nil {
		return err
	}

	_, err = db.Exec(`DELETE FROM edges`)
	return err
}

func InsertCallEdge(caller, callee string) error {
	db, err := DB()
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	INSERT INTO edges(from_symbol, to_symbol, type, source_qualified, target_qualified, kind)
	SELECT a.id, b.id, 'CALLS', ?, ?, 'CALLS'
	FROM symbols a, symbols b
	WHERE a.name = ? AND b.name = ?
	LIMIT 1
	`, caller, callee, caller, callee)

	return err
}

func GetCallers(name string) ([]string, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT a.name
	FROM edges e
	JOIN symbols a ON a.id = e.from_symbol
	JOIN symbols b ON b.id = e.to_symbol
	WHERE e.type='CALLS' AND b.name = ?
	`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		out = append(out, s)
	}
	return out, nil
}

func GetCallees(name string) ([]string, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT b.name
	FROM edges e
	JOIN symbols a ON a.id = e.from_symbol
	JOIN symbols b ON b.id = e.to_symbol
	WHERE e.type='CALLS' AND a.name = ?
	`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		out = append(out, s)
	}
	return out, nil
}

// GetTransitiveCallers performs transitive caller analysis.
// It first tries the new recursive CTE using qualified names (if edges have them),
// then falls back to the legacy BFS approach using bare names.
func GetTransitiveCallers(name string) ([]string, error) {
	// Try qualified-name CTE first: find a qualified name for this symbol
	db, err := DB()
	if err != nil {
		return nil, err
	}

	var qn string
	if strings.Contains(name, "::") {
		// Input is already a qualified name
		qn = name
	} else {
		err = db.QueryRow(`
			SELECT qualified_name FROM symbols
			WHERE name = ? AND qualified_name != ''
			LIMIT 1
		`, name).Scan(&qn)
	}

	if qn != "" {
		// Use the recursive CTE with qualified names
		results, cteErr := GetTransitiveCallersQN(qn, 2)
		if cteErr == nil && len(results) > 0 {
			// Extract bare names from qualified names for backward compatibility
			var names []string
			for _, r := range results {
				parts := extractNameFromQN(r)
				if parts != "" {
					names = append(names, parts)
				}
			}
			return names, nil
		}
	}

	// Fallback: legacy BFS using bare names
	return getTransitiveCallersLegacy(name)
}

// extractNameFromQN extracts the bare symbol name from a qualified name.
// "path/to/file.go::Struct.Method" → "Method"
// "path/to/file.go::Function" → "Function"
func extractNameFromQN(qn string) string {
	idx := lastIndexAny(qn, ".:")
	if idx >= 0 && idx < len(qn)-1 {
		return qn[idx+1:]
	}
	return qn
}

func lastIndexAny(s string, chars string) int {
	for i := len(s) - 1; i >= 0; i-- {
		for _, c := range chars {
			if rune(s[i]) == c {
				return i
			}
		}
	}
	return -1
}

// getTransitiveCallersLegacy is the original BFS implementation for backward compatibility.
func getTransitiveCallersLegacy(name string) ([]string, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{
		name: true, // prevent self-loop root revisit
	}

	queue := []string{name}
	var result []string

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		rows, err := db.Query(`
		SELECT a.name
		FROM edges e
		JOIN symbols a ON a.id = e.from_symbol
		JOIN symbols b ON b.id = e.to_symbol
		WHERE e.type = 'CALLS'
		AND b.name = ?
		`, current)
		if err != nil {
			return nil, err
		}

		var nextNodes []string

		for rows.Next() {
			var caller string

			if err := rows.Scan(&caller); err != nil {
				rows.Close()
				return nil, err
			}

			nextNodes = append(nextNodes, caller)
		}

		rows.Close()

		for _, caller := range nextNodes {
			if seen[caller] {
				continue
			}

			seen[caller] = true
			result = append(result, caller)
			queue = append(queue, caller)
		}
	}

	return result, nil
}

// GetAllEdges returns all CALLS edges as [from_symbol, to_symbol] string pairs.
// Used by the community detection module to build the undirected graph.
func GetAllEdges() ([][2]string, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT a.name, b.name
	FROM edges e
	JOIN symbols a ON a.id = e.from_symbol
	JOIN symbols b ON b.id = e.to_symbol
	WHERE e.type = 'CALLS'
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges [][2]string
	for rows.Next() {
		var a, b string
		if err := rows.Scan(&a, &b); err != nil {
			return nil, err
		}
		edges = append(edges, [2]string{a, b})
	}

	return edges, nil
}

// GetCallersQN returns the bare names of symbols with a CALLS edge into any
// symbol named `name`, matching on qualified names so cross-file edges (which
// have no to_symbol id) are included.
func GetCallersQN(name string) ([]string, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	qnRows, err := db.Query(`SELECT DISTINCT qualified_name FROM symbols WHERE name = ? AND qualified_name != ''`, name)
	if err != nil {
		return nil, err
	}
	var targets []string
	for qnRows.Next() {
		var qn string
		if err := qnRows.Scan(&qn); err == nil {
			targets = append(targets, qn)
		}
	}
	qnRows.Close()

	seen := map[string]bool{}
	var out []string
	for _, qn := range targets {
		rows, err := db.Query(`
			SELECT DISTINCT source_qualified FROM edges
			WHERE type = 'CALLS' AND target_qualified = ? AND source_qualified != ''
		`, qn)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var src string
			if err := rows.Scan(&src); err != nil {
				continue
			}
			bare := extractNameFromQN(src)
			if bare != "" && !seen[bare] {
				seen[bare] = true
				out = append(out, bare)
			}
		}
		rows.Close()
	}
	return out, nil
}

// GetFileDependencies returns the distinct qualified names of symbols called/used by any symbol inside the given file.
// This is used for Import-Aware Connectivity context generation.
func GetFileDependencies(filePath string) ([]string, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
		SELECT DISTINCT target_qualified
		FROM edges
		WHERE source_qualified LIKE ?
		AND target_qualified != ''
	`, filePath+"::%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deps []string
	for rows.Next() {
		var dep string
		if err := rows.Scan(&dep); err == nil {
			deps = append(deps, dep)
		}
	}
	return deps, nil
}