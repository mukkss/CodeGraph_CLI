package unit

import (
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

func TestStoreEmbeddings_RoundTrip(t *testing.T) {
	testutil.StoreWorkspace(t)

	vec := []float32{0.25, -1.5, 3.1415927, 0}
	if err := store.SaveEmbedding("a.go::Run", "function", "a.go", "hash1", "nomic", vec); err != nil {
		t.Fatalf("SaveEmbedding: %v", err)
	}

	recs, err := store.GetAllEmbeddings()
	if err != nil {
		t.Fatalf("GetAllEmbeddings: %v", err)
	}
	if len(recs) != 1 {
		t.Fatalf("expected 1 record, got %d", len(recs))
	}
	r := recs[0]
	if r.QualifiedName != "a.go::Run" || r.NodeKind != "function" || r.FilePath != "a.go" ||
		r.ContentHash != "hash1" || r.ModelName != "nomic" || r.Dimension != 4 {
		t.Errorf("metadata mismatch: %+v", r)
	}
	if len(r.Vector) != len(vec) {
		t.Fatalf("vector length = %d; want %d", len(r.Vector), len(vec))
	}
	for i := range vec {
		if r.Vector[i] != vec[i] {
			t.Errorf("vector[%d] = %v; want %v (bit-exact float32 expected)", i, r.Vector[i], vec[i])
		}
	}
	if r.UpdatedAt.IsZero() {
		// UpdatedAt is not parsed from the DB (string scan only); document current behavior.
		t.Log("UpdatedAt is not populated by GetAllEmbeddings (known limitation)")
	}
}

func TestStoreEmbeddings_SaveUpsertsByQualifiedName(t *testing.T) {
	testutil.StoreWorkspace(t)

	if err := store.SaveEmbedding("a.go::Run", "function", "a.go", "h1", "m", []float32{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveEmbedding("a.go::Run", "function", "a.go", "h2", "m2", []float32{3, 4, 5}); err != nil {
		t.Fatal(err)
	}

	n, _ := store.CountEmbeddings()
	if n != 1 {
		t.Errorf("CountEmbeddings = %d; want 1 after upsert", n)
	}
	recs, _ := store.GetAllEmbeddings()
	if len(recs) != 1 {
		t.Fatalf("expected 1 record, got %d", len(recs))
	}
	if recs[0].ContentHash != "h2" || recs[0].ModelName != "m2" || recs[0].Dimension != 3 || len(recs[0].Vector) != 3 {
		t.Errorf("upsert did not replace fields: %+v", recs[0])
	}
}

func TestStoreEmbeddings_GetEmbeddingHash(t *testing.T) {
	testutil.StoreWorkspace(t)

	if h, err := store.GetEmbeddingHash("missing"); err != nil || h != "" {
		t.Errorf("missing hash = %q, %v; want empty, nil", h, err)
	}
	_ = store.SaveEmbedding("a.go::Run", "function", "a.go", "abc", "m", []float32{1})
	if h, err := store.GetEmbeddingHash("a.go::Run"); err != nil || h != "abc" {
		t.Errorf("hash = %q, %v; want abc, nil", h, err)
	}
}

func TestStoreEmbeddings_DeleteEmbedding(t *testing.T) {
	testutil.StoreWorkspace(t)

	_ = store.SaveEmbedding("a.go::A", "function", "a.go", "h", "m", []float32{1})
	_ = store.SaveEmbedding("a.go::B", "function", "a.go", "h", "m", []float32{1})

	if err := store.DeleteEmbedding("a.go::A"); err != nil {
		t.Fatal(err)
	}
	n, _ := store.CountEmbeddings()
	if n != 1 {
		t.Errorf("count after delete = %d; want 1", n)
	}
}

func TestStoreEmbeddings_DeleteNotIn(t *testing.T) {
	testutil.StoreWorkspace(t)

	_ = store.SaveEmbedding("a.go::A", "function", "a.go", "h", "m", []float32{1})
	_ = store.SaveEmbedding("a.go::B", "function", "a.go", "h", "m", []float32{1})
	_ = store.SaveEmbedding("b.go::C", "function", "b.go", "h", "m", []float32{1})

	removed, err := store.DeleteEmbeddingsNotIn(map[string]bool{"a.go::A": true})
	if err != nil {
		t.Fatal(err)
	}
	if removed != 2 {
		t.Errorf("removed = %d; want 2", removed)
	}
	recs, _ := store.GetAllEmbeddings()
	if len(recs) != 1 || recs[0].QualifiedName != "a.go::A" {
		t.Errorf("remaining = %+v; want only a.go::A", recs)
	}
}

func TestStoreEmbeddings_CountEmptyIsZero(t *testing.T) {
	testutil.StoreWorkspace(t)

	n, err := store.CountEmbeddings()
	if err != nil || n != 0 {
		t.Errorf("CountEmbeddings = %d, %v; want 0, nil", n, err)
	}
}
