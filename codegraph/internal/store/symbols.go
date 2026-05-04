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

// Symbol represents a code symbol stored in the graph database.
type Symbol struct {
	Kind      string
	Name      string
	Path      string
	Line      int
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
}

func ListSymbols() ([]Symbol, error) {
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

	var out []Symbol
	for rows.Next() {
		var x Symbol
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

// SymbolExists returns true if the symbol name exists in the database.
func SymbolExists(name string) (bool, error) {
	db, err := DB()
	if err != nil {
		return false, err
	}

	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM symbols WHERE name = ?`, name).Scan(&count)
	return count > 0, err
}
func SearchSymbols(query string, limit int) ([]Symbol, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT s.kind, s.name, f.path, s.line, s.start_line, s.start_col, s.end_line, s.end_col
	FROM symbols s
	JOIN files f ON f.id = s.file_id
	WHERE s.name LIKE ? OR f.path LIKE ?
	LIMIT ?
	`, "%"+query+"%", "%"+query+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Symbol
	for rows.Next() {
		var x Symbol
		rows.Scan(&x.Kind, &x.Name, &x.Path, &x.Line, &x.StartLine, &x.StartCol, &x.EndLine, &x.EndCol)
		out = append(out, x)
	}
	return out, nil
}
