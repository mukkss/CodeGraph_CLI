package store

func ClearSymbolsForFile(path string) error {
	db, err := DB()
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	DELETE FROM symbols
	WHERE file_id = (
		SELECT id FROM files WHERE path = ?
	)
	`, path)

	return err
}

func InsertSymbol(path, name, kind string, line int, startLine, startCol, endLine, endCol int) error {
	db, err := DB()
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	INSERT INTO symbols(file_id, name, kind, line, start_line, start_col, end_line, end_col)
	SELECT id, ?, ?, ?, ?, ?, ?, ?
	FROM files
	WHERE path = ?
	`, name, kind, line, startLine, startCol, endLine, endCol, path)

	return err
}

func ListSymbols() ([]struct {
	Kind      string
	Name      string
	Path      string
	Line      int
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
}, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT s.kind, s.name, f.path, s.line, s.start_line, s.start_col, s.end_line, s.end_col
	FROM symbols s
	JOIN files f ON f.id = s.file_id
	ORDER BY f.path, s.line
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []struct {
		Kind      string
		Name      string
		Path      string
		Line      int
		StartLine int
		StartCol  int
		EndLine   int
		EndCol    int
	}

	for rows.Next() {
		var x struct {
			Kind      string
			Name      string
			Path      string
			Line      int
			StartLine int
			StartCol  int
			EndLine   int
			EndCol    int
		}

		rows.Scan(&x.Kind, &x.Name, &x.Path, &x.Line, &x.StartLine, &x.StartCol, &x.EndLine, &x.EndCol)
		out = append(out, x)
	}

	return out, nil
}

// GetFilesForSymbols returns distinct file paths containing any of the given symbol names.
func GetFilesForSymbols(names []string) ([]string, error) {
	if len(names) == 0 {
		return nil, nil
	}
	db, err := DB()
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var paths []string

	for _, name := range names {
		var path string
		err := db.QueryRow(`
		SELECT f.path FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE s.name = ? LIMIT 1
		`, name).Scan(&path)
		if err == nil && !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}

	return paths, nil
}