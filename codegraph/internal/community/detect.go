package community

import "sort"

const (
	maxCommunityFraction = 0.25 // communities > 25% of graph get split
	minSplitSize         = 10   // only split if community has at least this many nodes
)

// DetectCommunities groups graph nodes into meaningful clusters using
// Louvain modularity optimization. Direct translation of Python's cluster().
//
// Output: map[communityID][]nodeIDs
//   - Community 0 = largest community
//   - Sorted largest → smallest
//   - Node IDs within each community are sorted (determinism)
//   - Stable across runs (fixed seed in partition)
func DetectCommunities(g *Graph) map[int][]string {
	// Empty graph
	if len(g.Nodes) == 0 {
		return map[int][]string{}
	}

	// No edges: each node is its own community
	if !hasEdges(g) {
		result := make(map[int][]string, len(g.Nodes))
		for i, n := range sortedNodes(g) {
			result[i] = []string{n}
		}
		return result
	}

	// Separate isolates from connected nodes
	isolates := findIsolates(g)
	isolateSet := make(map[string]bool, len(isolates))
	for _, n := range isolates {
		isolateSet[n] = true
	}

	connectedNodes := make([]string, 0, len(g.Nodes)-len(isolates))
	for n := range g.Nodes {
		if !isolateSet[n] {
			connectedNodes = append(connectedNodes, n)
		}
	}
	sort.Strings(connectedNodes)

	// Run partition on connected subgraph only
	raw := make(map[int][]string)
	if len(connectedNodes) > 0 {
		connected := subgraph(g, connectedNodes)
		part := partition(connected)
		// Invert: communityID -> []node
		for node, cid := range part {
			raw[cid] = append(raw[cid], node)
		}
	}

	// Each isolate becomes its own community
	nextCID := 0
	for cid := range raw {
		if cid >= nextCID {
			nextCID = cid + 1
		}
	}
	for _, node := range isolates {
		raw[nextCID] = []string{node}
		nextCID++
	}

	// Split oversized communities
	// maxSize = max(10, 25% of total nodes)  — identical to Python
	maxSize := minSplitSize
	if quarter := len(g.Nodes) / 4; quarter > maxSize {
		maxSize = quarter
	}

	var finalCommunities [][]string
	for _, nodes := range raw {
		if len(nodes) > maxSize {
			finalCommunities = append(finalCommunities, splitCommunity(g, nodes, 0)...)
		} else {
			finalCommunities = append(finalCommunities, nodes)
		}
	}

	// Sort largest → smallest; tie-break by first node name for stability
	sort.SliceStable(finalCommunities, func(i, j int) bool {
		li, lj := len(finalCommunities[i]), len(finalCommunities[j])
		if li != lj {
			return li > lj
		}
		if len(finalCommunities[i]) > 0 && len(finalCommunities[j]) > 0 {
			return finalCommunities[i][0] < finalCommunities[j][0]
		}
		return false
	})

	// Assign IDs 0,1,2,... and sort nodes within each community
	result := make(map[int][]string, len(finalCommunities))
	for i, nodes := range finalCommunities {
		sorted := make([]string, len(nodes))
		copy(sorted, nodes)
		sort.Strings(sorted)
		result[i] = sorted
	}
	return result
}
