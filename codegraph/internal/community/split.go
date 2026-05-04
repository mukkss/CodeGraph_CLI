package community

import "sort"

const maxSplitDepth = 3

// splitCommunity attempts to split a large community by running partition
// on its subgraph. Direct translation of Python's _split_community().
//
// depth limits recursion to maxSplitDepth (3) to prevent stack overflow
// on pathological graphs — not in the Python reference, added as a Go safety measure.
func splitCommunity(g *Graph, nodes []string, depth int) [][]string {
	// Hard recursion cap
	if depth >= maxSplitDepth {
		sorted := make([]string, len(nodes))
		copy(sorted, nodes)
		sort.Strings(sorted)
		return [][]string{sorted}
	}

	sg := subgraph(g, nodes)

	// No edges in subgraph → split every node into its own community
	if !hasEdges(sg) {
		sorted := make([]string, len(nodes))
		copy(sorted, nodes)
		sort.Strings(sorted)
		result := make([][]string, len(sorted))
		for i, n := range sorted {
			result[i] = []string{n}
		}
		return result
	}

	// Run partition on the subgraph
	part := partition(sg)

	// Invert: communityID → []node
	subComms := make(map[int][]string)
	for node, cid := range part {
		subComms[cid] = append(subComms[cid], node)
	}

	// If partition couldn't split (only 1 sub-community), keep original
	if len(subComms) <= 1 {
		sorted := make([]string, len(nodes))
		copy(sorted, nodes)
		sort.Strings(sorted)
		return [][]string{sorted}
	}

	// Return sorted sub-communities
	result := make([][]string, 0, len(subComms))
	for _, ns := range subComms {
		sorted := make([]string, len(ns))
		copy(sorted, ns)
		sort.Strings(sorted)
		result = append(result, sorted)
	}
	return result
}
