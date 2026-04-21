package store

// GetFileSymbolCounts returns per-file symbol counts for god-file detection.
func GetFileSymbolCounts() ([]struct {
	Path        string
	Language    string
	SymbolCount int
}, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT f.path, f.language, COUNT(s.id) as symbol_count
	FROM files f
	LEFT JOIN symbols s ON s.file_id = f.id
	GROUP BY f.id
	ORDER BY symbol_count DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []struct {
		Path        string
		Language    string
		SymbolCount int
	}
	for rows.Next() {
		var x struct {
			Path        string
			Language    string
			SymbolCount int
		}
		rows.Scan(&x.Path, &x.Language, &x.SymbolCount)
		out = append(out, x)
	}
	return out, nil
}

// GetFileCouplingScores returns per-file incoming + outgoing call counts.
func GetFileCouplingScores() ([]struct {
	Path         string
	IncomingCalls int
	OutgoingCalls int
	CouplingScore int
}, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT
		f.path,
		COALESCE(inc.cnt, 0) AS incoming,
		COALESCE(out.cnt, 0) AS outgoing
	FROM files f
	LEFT JOIN (
		SELECT s.file_id, COUNT(*) AS cnt
		FROM edges e
		JOIN symbols s ON s.id = e.to_symbol
		WHERE e.type = 'CALLS'
		GROUP BY s.file_id
	) inc ON inc.file_id = f.id
	LEFT JOIN (
		SELECT s.file_id, COUNT(*) AS cnt
		FROM edges e
		JOIN symbols s ON s.id = e.from_symbol
		WHERE e.type = 'CALLS'
		GROUP BY s.file_id
	) out ON out.file_id = f.id
	ORDER BY (COALESCE(inc.cnt, 0) + COALESCE(out.cnt, 0)) DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []struct {
		Path          string
		IncomingCalls int
		OutgoingCalls int
		CouplingScore int
	}
	for rows.Next() {
		var x struct {
			Path          string
			IncomingCalls int
			OutgoingCalls int
			CouplingScore int
		}
		rows.Scan(&x.Path, &x.IncomingCalls, &x.OutgoingCalls)
		x.CouplingScore = x.IncomingCalls + x.OutgoingCalls
		out = append(out, x)
	}
	return out, nil
}

// GetAllCallEdges returns all CALLS edges as (caller_name, callee_name) pairs for cycle detection.
func GetAllCallEdges() ([]struct{ Caller, Callee string }, error) {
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

	var out []struct{ Caller, Callee string }
	for rows.Next() {
		var x struct{ Caller, Callee string }
		rows.Scan(&x.Caller, &x.Callee)
		out = append(out, x)
	}
	return out, nil
}

// GetGraphStats returns a summary of graph size for snapshot tracking.
func GetGraphStats() (fileCount, symbolCount, edgeCount int, err error) {
	db, err := DB()
	if err != nil {
		return
	}
	db.QueryRow(`SELECT COUNT(*) FROM files`).Scan(&fileCount)
	db.QueryRow(`SELECT COUNT(*) FROM symbols`).Scan(&symbolCount)
	db.QueryRow(`SELECT COUNT(*) FROM edges`).Scan(&edgeCount)
	return
}

// SaveSnapshot stores a drift snapshot in the snapshots table.
func SaveSnapshot(fileCount, symbolCount, edgeCount, godFileCount, cycleCount int) error {
	db, err := DB()
	if err != nil {
		return err
	}
	_, err = db.Exec(`
	INSERT INTO snapshots(file_count, symbol_count, edge_count, god_file_count, cycle_count)
	VALUES(?,?,?,?,?)
	`, fileCount, symbolCount, edgeCount, godFileCount, cycleCount)
	return err
}

// GetLastSnapshot retrieves the previous snapshot for regression comparison.
func GetLastSnapshot() (fileCount, symbolCount, edgeCount, godFileCount, cycleCount int, createdAt string, err error) {
	db, err := DB()
	if err != nil {
		return
	}
	err = db.QueryRow(`
	SELECT file_count, symbol_count, edge_count, god_file_count, cycle_count, created_at
	FROM snapshots
	ORDER BY id DESC
	LIMIT 1
	`).Scan(&fileCount, &symbolCount, &edgeCount, &godFileCount, &cycleCount, &createdAt)
	return
}
