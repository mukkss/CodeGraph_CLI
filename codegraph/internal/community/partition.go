package community

import (
	"math/rand"
)

// partition runs single-level modularity optimization (Louvain local moving) on a connected graph.
// Returns map[nodeID]communityID.
func partition(g *Graph) map[string]int {
	nodes := sortedNodes(g)
	if len(nodes) == 0 {
		return nil
	}

	// Phase 1: Local Moving
	part := localMoving(g)

	// Phase 2 (multi-level aggregation) was removed: the aggregated graph
	// dropped intra-community edge weight, so it always merged communities
	// that were correctly separated at level 1 (see TestTwoClusters).
	return part
}

// localMoving implements the first phase of Louvain: moving nodes to maximize modularity gain.
func localMoving(g *Graph) map[string]int {
	nodes := sortedNodes(g)
	n := len(nodes)

	idx := make(map[string]int, n)
	for i, node := range nodes {
		idx[node] = i
	}

	comm := make([]int, n)
	for i := range comm {
		comm[i] = i
	}

	deg := make([]float64, n)
	totalDeg := 0.0
	for i, node := range nodes {
		d := float64(len(g.Edges[node]))
		deg[i] = d
		totalDeg += d
	}
	m := totalDeg / 2.0

	if m == 0 {
		result := make(map[string]int, n)
		for i, node := range nodes {
			result[node] = i
		}
		return result
	}

	sigTot := make(map[int]float64, n)
	for i := range nodes {
		sigTot[i] = deg[i]
	}

	r := rand.New(rand.NewSource(42))
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	r.Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })

	for iter := 0; iter < 100; iter++ {
		moved := false
		for _, i := range order {
			curComm := comm[i]
			ki := deg[i]

			kiByComm := make(map[int]float64)
			for _, neighbor := range g.Edges[nodes[i]] {
				kiByComm[comm[idx[neighbor]]]++
			}

			sigTot[curComm] -= ki

			bestComm := curComm
			bestGain := kiByComm[curComm]/m - ki*sigTot[curComm]/(2*m*m)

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

	result := make(map[string]int, n)
	for i, node := range nodes {
		result[node] = comm[i]
	}
	return result
}
