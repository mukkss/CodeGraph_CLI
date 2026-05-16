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

// Search performs a hybrid search combining semantic similarity and keyword matching
// using Reciprocal Rank Fusion (RRF).
func Search(queryVec []float32, query string, topN int) ([]SearchResult, error) {
	records, err := store.GetAllEmbeddings()
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, nil
	}

	// 1. Get Keyword Ranks
	kwResults, err := store.SearchSymbols(query, topN*3)
	if err != nil {
		return nil, err
	}
	kwRanks := make(map[string]int)
	for i, r := range kwResults {
		kwRanks[r.QualifiedName] = i + 1
	}

	// 2. Get Semantic Ranks
	type semResult struct {
		r     store.EmbeddingRecord
		score float32
	}
	var semResults []semResult
	for _, r := range records {
		if len(r.Vector) > 0 {
			semResults = append(semResults, semResult{
				r:     r,
				score: cosine(queryVec, r.Vector),
			})
		}
	}
	sort.Slice(semResults, func(i, j int) bool {
		return semResults[i].score > semResults[j].score
	})

	semRanks := make(map[string]int)
	for i, sr := range semResults {
		semRanks[sr.r.QualifiedName] = i + 1
	}

	// 3. Reciprocal Rank Fusion (RRF)
	const rrfK = 60
	results := make([]SearchResult, 0, len(semResults))
	for _, sr := range semResults {
		qn := sr.r.QualifiedName

		semRank := semRanks[qn]
		kwRank, ok := kwRanks[qn]
		if !ok {
			kwRank = 1000 // Penalty for not appearing in keyword search
		}

		rrfScore := (1.0 / float32(rrfK+semRank)) + (1.0 / float32(rrfK+kwRank))

		results = append(results, SearchResult{
			QualifiedName: qn,
			FilePath:      sr.r.FilePath,
			Kind:          sr.r.NodeKind,
			SemanticScore: sr.score,
			KeywordScore:  float32(kwRank), // store rank here for debugging
			FinalScore:    rrfScore,
		})
	}

	// Sort descending by RRF score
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
