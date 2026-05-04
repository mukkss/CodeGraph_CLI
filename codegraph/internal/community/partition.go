package community

import (
	"math/rand"
)

// partition runs Louvain modularity optimization on a connected graph.
// Returns map[nodeID]communityID.
//
// This is the Go equivalent of the Python reference's _partition() —
// it implements the networkx Louvain fallback algorithm from scratch
// since no equivalent library exists in Go stdlib.
//
// Key properties:
//   - Fixed seed (42) for determinism across runs
//   - Hard cap of 100 iterations to avoid infinite loops
//   - Operates only on connected nodes (isolates must be excluded upstream)
func partition(g *Graph) map[string]int {
	nodes := sortedNodes(g)
	n := len(nodes)
	if n == 0 {
		return nil
	}

	// Build index for O(1) name → index lookup
	idx := make(map[string]int, n)
	for i, node := range nodes {
		idx[node] = i
	}

	// Phase 0: each node starts in its own community
	comm := make([]int, n)
	for i := range comm {
		comm[i] = i
	}

	// Degree of each node (edge count in undirected graph)
	deg := make([]float64, n)
	totalDeg := 0.0
	for i, node := range nodes {
		d := float64(len(g.Edges[node]))
		deg[i] = d
		totalDeg += d
	}
	m := totalDeg / 2.0 // number of distinct edges

	// If no edges, return trivial partition
	if m == 0 {
		result := make(map[string]int, n)
		for i, node := range nodes {
			result[node] = i
		}
		return result
	}

	// sigTot[c] = sum of degrees of all nodes in community c
	sigTot := make(map[int]float64, n)
	for i := range nodes {
		sigTot[i] = deg[i]
	}

	// Seeded shuffle for deterministic node processing order
	r := rand.New(rand.NewSource(42))
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	r.Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })

	// Phase 1: local moving — move each node to the neighbor community
	// that maximizes modularity gain. Repeat until no improvement.
	//
	// Modularity gain of placing node i (currently removed) into community c:
	//   gain(c) = k_i,c / m  -  k_i * Σ_tot[c] / (2 * m²)
	// where k_i,c = edges from i to community c.
	for iter := 0; iter < 100; iter++ {
		moved := false

		for _, i := range order {
			curComm := comm[i]
			ki := deg[i]

			// Count edges from node i to each community
			kiByComm := make(map[int]float64)
			for _, neighbor := range g.Edges[nodes[i]] {
				kiByComm[comm[idx[neighbor]]]++
			}

			// Temporarily remove i from its community
			sigTot[curComm] -= ki

			// Baseline: gain of putting i back in its current community
			bestComm := curComm
			bestGain := kiByComm[curComm]/m - ki*sigTot[curComm]/(2*m*m)

			// Evaluate each neighboring community
			for c, kiIn := range kiByComm {
				if c == curComm {
					continue
				}
				gain := kiIn/m - ki*sigTot[c]/(2*m*m)
				if gain > bestGain {
					bestGain = gain
					bestComm = c
				}
			}

			// Commit the move
			comm[i] = bestComm
			sigTot[bestComm] += ki

			if bestComm != curComm {
				moved = true
				if sigTot[curComm] <= 0 {
					delete(sigTot, curComm)
				}
			}
		}

		if !moved {
			break
		}
	}

	// Build named result
	result := make(map[string]int, n)
	for i, node := range nodes {
		result[node] = comm[i]
	}
	return result
}
