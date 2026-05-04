package store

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
	INSERT INTO edges(from_symbol, to_symbol, type)
	SELECT a.id, b.id, 'CALLS'
	FROM symbols a, symbols b
	WHERE a.name = ? AND b.name = ?
	LIMIT 1
	`, caller, callee)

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

func GetTransitiveCallers(name string) ([]string, error) {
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