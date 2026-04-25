package store

import "database/sql"

func UpsertFile(path, language, hash string) error {
	db, err := DB()
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	INSERT INTO files(path, language, hash)
	VALUES(?,?,?)
	ON CONFLICT(path)
	DO UPDATE SET
	language=excluded.language,
	hash=excluded.hash,
	updated_at=CURRENT_TIMESTAMP
	`, path, language, hash)

	return err
}

func GetFileHash(path string) (string, error) {
	db, err := DB()
	if err != nil {
		return "", err
	}

	var hash string
	err = db.QueryRow(`
	SELECT hash FROM files WHERE path = ?
	`, path).Scan(&hash)

	if err == sql.ErrNoRows {
		return "", nil
	}

	return hash, err
}

func DeleteFile(path string) error {
	db, err := DB()
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
	DELETE FROM edges
	WHERE from_symbol IN (
		SELECT s.id
		FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE f.path = ?
	)
	OR to_symbol IN (
		SELECT s.id
		FROM symbols s
		JOIN files f ON f.id = s.file_id
		WHERE f.path = ?
	)
	`, path, path)

	if err != nil {
		return err
	}

	_, err = tx.Exec(`
	DELETE FROM symbols
	WHERE file_id = (
		SELECT id FROM files WHERE path = ?
	)
	`, path)

	if err != nil {
		return err
	}

	_, err = tx.Exec(`
	DELETE FROM files WHERE path = ?
	`, path)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func ListFiles() ([]struct {
	Path     string
	Language string
}, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT path, language
	FROM files
	ORDER BY language, path
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []struct {
		Path     string
		Language string
	}

	for rows.Next() {
		var x struct {
			Path     string
			Language string
		}

		rows.Scan(&x.Path, &x.Language)
		out = append(out, x)
	}

	return out, nil
}

func GetIndexedPaths() ([]string, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT path FROM files
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string

	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, err
		}
		out = append(out, path)
	}

	return out, nil
}