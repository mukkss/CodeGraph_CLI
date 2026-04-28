package embeddings

import (
	"math"
	"sort"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// SearchResult is a ranked match from a semantic or hybrid search.
type SearchResult struct {
	QualifiedName string
	FilePath      string
	Kind          string
	SemanticScore float32
	KeywordScore  float32
	FinalScore    float32
}

// Search performs a hybrid search combining semantic similarity and keyword matching.
//
// final_score = 0.6 * semantic_score + 0.4 * keyword_score
func Search(queryVec []float32, query string, topN int) ([]SearchResult, error) {
	records, err := store.GetAllEmbeddings()
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, nil
	}

	queryLower := strings.ToLower(query)
	results := make([]SearchResult, 0, len(records))

	for _, r := range records {
		if len(r.Vector) == 0 {
			continue
		}

		sem := cosine(queryVec, r.Vector)
		kw := keywordScore(r.QualifiedName, r.FilePath, queryLower)
		final := 0.6*sem + 0.4*kw

		results = append(results, SearchResult{
			QualifiedName: r.QualifiedName,
			FilePath:      r.FilePath,
			Kind:          r.NodeKind,
			SemanticScore: sem,
			KeywordScore:  kw,
			FinalScore:    final,
		})
	}

	// Sort descending by final score
	sort.Slice(results, func(i, j int) bool {
		return results[i].FinalScore > results[j].FinalScore
	})

	if topN > 0 && len(results) > topN {
		results = results[:topN]
	}

	return results, nil
}

// cosine computes cosine similarity between two float32 vectors.
// Returns 0 if either vector has zero magnitude.
func cosine(a, b []float32) float32 {
	n := len(a)
	if n > len(b) {
		n = len(b)
	}

	var dot, normA, normB float64
	for i := 0; i < n; i++ {
		ai, bi := float64(a[i]), float64(b[i])
		dot += ai * bi
		normA += ai * ai
		normB += bi * bi
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return float32(dot / (math.Sqrt(normA) * math.Sqrt(normB)))
}

// keywordScore returns a 0.0–1.0 score based on how well the query
// matches the symbol name and file path as keywords.
func keywordScore(qualifiedName, filePath, queryLower string) float32 {
	nameLower := strings.ToLower(qualifiedName)
	pathLower := strings.ToLower(filePath)

	words := strings.Fields(queryLower)
	if len(words) == 0 {
		return 0
	}

	matched := 0
	for _, w := range words {
		if strings.Contains(nameLower, w) || strings.Contains(pathLower, w) {
			matched++
		}
	}

	return float32(matched) / float32(len(words))
}
