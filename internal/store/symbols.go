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

func InsertSymbol(path, name, kind string, line int) error {
	db, err := DB()
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	INSERT INTO symbols(file_id, name, kind, line)
	SELECT id, ?, ?, ?
	FROM files
	WHERE path = ?
	`, name, kind, line, path)

	return err
}

func ListSymbols() ([]struct {
	Kind string
	Name string
	Path string
	Line int
}, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT s.kind, s.name, f.path, s.line
	FROM symbols s
	JOIN files f ON f.id = s.file_id
	ORDER BY f.path, s.line
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []struct {
		Kind string
		Name string
		Path string
		Line int
	}

	for rows.Next() {
		var x struct {
			Kind string
			Name string
			Path string
			Line int
		}

		rows.Scan(&x.Kind, &x.Name, &x.Path, &x.Line)
		out = append(out, x)
	}

	return out, nil
}