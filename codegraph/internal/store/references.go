package store

// ReferenceEdge is a single edge reduced to qualified names.
// Used by the dead-code analysis to find which symbols are referenced.
type ReferenceEdge struct {
	SourceQN string
	TargetQN string
}

// ListReferenceEdges returns every edge as its source and target qualified names.
// Target names may be bare (unresolved) when ResolveBareEdges has not matched them.
func ListReferenceEdges() ([]ReferenceEdge, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT source_qualified, target_qualified
	FROM edges
	WHERE target_qualified != ''
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ReferenceEdge
	for rows.Next() {
		var r ReferenceEdge
		if err := rows.Scan(&r.SourceQN, &r.TargetQN); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
