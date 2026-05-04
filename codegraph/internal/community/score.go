package community

import "math"

// CohesionScore measures how tightly connected a community is.
// Direct translation of Python's cohesion_score().
//
// Formula: actual_intra_edges / (n * (n-1) / 2)
// Returns a value in [0.0, 1.0], rounded to 2 decimal places.
// Single-node communities return 1.0 (perfectly cohesive by definition).
func CohesionScore(g *Graph, nodes []string) float64 {
	n := len(nodes)
	if n <= 1 {
		return 1.0
	}

	possible := float64(n) * float64(n-1) / 2.0
	if possible == 0 {
		return 0.0
	}

	// Build a fast lookup set for the community
	nodeSet := make(map[string]bool, n)
	for _, nd := range nodes {
		nodeSet[nd] = true
	}

	// Count intra-community edges. Since edges are stored bidirectionally,
	// only count edge (a,b) when b > a to avoid double-counting.
	actual := 0
	for _, node := range nodes {
		for _, neighbor := range g.Edges[node] {
			if nodeSet[neighbor] && neighbor > node {
				actual++
			}
		}
	}

	raw := float64(actual) / possible
	return math.Round(raw*100) / 100
}

// ScoreAll computes the cohesion score for every community in the map.
// Direct translation of Python's score_all().
func ScoreAll(g *Graph, communities map[int][]string) map[int]float64 {
	scores := make(map[int]float64, len(communities))
	for cid, nodes := range communities {
		scores[cid] = CohesionScore(g, nodes)
	}
	return scores
}
