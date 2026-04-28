package store

import (
	"database/sql"
	"encoding/binary"
	"math"
	"time"
)

// EmbeddingRecord is a stored vector for a single graph node.
type EmbeddingRecord struct {
	QualifiedName string
	NodeKind      string
	FilePath      string
	ContentHash   string
	ModelName     string
	Dimension     int
	Vector        []float32
	UpdatedAt     time.Time
}

// SaveEmbedding inserts or replaces a vector in the embeddings table.
func SaveEmbedding(qualifiedName, nodeKind, filePath, contentHash, modelName string, vec []float32) error {
	db, err := DB()
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	INSERT INTO embeddings(qualified_name, node_kind, file_path, content_hash, model_name, dimension, vector, updated_at)
	VALUES(?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	ON CONFLICT(qualified_name) DO UPDATE SET
		node_kind    = excluded.node_kind,
		file_path    = excluded.file_path,
		content_hash = excluded.content_hash,
		model_name   = excluded.model_name,
		dimension    = excluded.dimension,
		vector       = excluded.vector,
		updated_at   = CURRENT_TIMESTAMP
	`, qualifiedName, nodeKind, filePath, contentHash, modelName, len(vec), float32sToBytes(vec))

	return err
}

// GetEmbeddingHash returns the stored content_hash for a qualified name,
// or empty string if not yet embedded.
func GetEmbeddingHash(qualifiedName string) (string, error) {
	db, err := DB()
	if err != nil {
		return "", err
	}

	var hash string
	err = db.QueryRow(`SELECT content_hash FROM embeddings WHERE qualified_name = ?`, qualifiedName).Scan(&hash)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return hash, err
}

// GetAllEmbeddings loads all stored embedding records for search.
func GetAllEmbeddings() ([]EmbeddingRecord, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
	SELECT qualified_name, node_kind, file_path, content_hash, model_name, dimension, vector, updated_at
	FROM embeddings
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []EmbeddingRecord
	for rows.Next() {
		var r EmbeddingRecord
		var blob []byte
		var updatedStr string

		if err := rows.Scan(
			&r.QualifiedName, &r.NodeKind, &r.FilePath,
			&r.ContentHash, &r.ModelName, &r.Dimension,
			&blob, &updatedStr,
		); err != nil {
			return nil, err
		}

		r.Vector = bytesToFloat32s(blob)
		out = append(out, r)
	}

	return out, nil
}

// DeleteEmbedding removes a stored embedding by qualified name.
func DeleteEmbedding(qualifiedName string) error {
	db, err := DB()
	if err != nil {
		return err
	}

	_, err = db.Exec(`DELETE FROM embeddings WHERE qualified_name = ?`, qualifiedName)
	return err
}

// DeleteEmbeddingsNotIn removes embeddings whose qualified_name is not in the given set.
func DeleteEmbeddingsNotIn(names map[string]bool) (int, error) {
	db, err := DB()
	if err != nil {
		return 0, err
	}

	rows, err := db.Query(`SELECT qualified_name FROM embeddings`)
	if err != nil {
		return 0, err
	}
	var toDelete []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		if !names[name] {
			toDelete = append(toDelete, name)
		}
	}
	rows.Close()

	for _, name := range toDelete {
		db.Exec(`DELETE FROM embeddings WHERE qualified_name = ?`, name)
	}

	return len(toDelete), nil
}

// CountEmbeddings returns the total number of stored embeddings.
func CountEmbeddings() (int, error) {
	db, err := DB()
	if err != nil {
		return 0, err
	}
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM embeddings`).Scan(&n)
	return n, nil
}

// ── Vector encoding helpers ────────────────────────────────────────────────

func float32sToBytes(vecs []float32) []byte {
	buf := make([]byte, len(vecs)*4)
	for i, v := range vecs {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
	}
	return buf
}

func bytesToFloat32s(b []byte) []float32 {
	if len(b)%4 != 0 {
		return nil
	}
	vecs := make([]float32, len(b)/4)
	for i := range vecs {
		bits := binary.LittleEndian.Uint32(b[i*4:])
		vecs[i] = math.Float32frombits(bits)
	}
	return vecs
}
