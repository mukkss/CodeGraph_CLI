package community

import (
	"fmt"
	"math/rand"
)

// partition runs multi-level modularity optimization (Louvain/Leiden core) on a connected graph.
// Returns map[nodeID]communityID.
func partition(g *Graph) map[string]int {
	nodes := sortedNodes(g)
	n := len(nodes)
	if n == 0 {
		return nil
	}

	// Phase 1: Local Moving
	part := localMoving(g)

	// Phase 2: Aggregation (Multi-Level)
	// If the number of communities is significantly smaller than nodes,
	// we aggregate and recurse to find higher-level structures.
	communities := make(map[int][]string)
	for node, cid := range part {
		communities[cid] = append(communities[cid], node)
	}

	if len(communities) == n || len(communities) <= 1 {
		return part
	}

	// Build aggregate graph
	aggNodes := make([]string, 0, len(communities))
	cidToIdx := make(map[int]int)
	for cid := range communities {
		cidToIdx[cid] = len(aggNodes)
		aggNodes = append(aggNodes, fmt.Sprintf("comm-%d", cid))
	}

	aggEdges := make([][2]string, 0)
	for cid, members := range communities {
		for _, node := range members {
			for _, nb := range g.Edges[node] {
				nbCid := part[nb]
				if nbCid != cid {
					aggEdges = append(aggEdges, [2]string{
						aggNodes[cidToIdx[cid]],
						aggNodes[cidToIdx[nbCid]],
					})
				}
			}
		}
	}

	aggGraph := BuildGraph(aggNodes, aggEdges)
	aggPart := partition(aggGraph)

	// Phase 3: Projection
	finalPart := make(map[string]int)
	for node, cid := range part {
		finalPart[node] = aggPart[aggNodes[cidToIdx[cid]]]
	}

	return finalPart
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
