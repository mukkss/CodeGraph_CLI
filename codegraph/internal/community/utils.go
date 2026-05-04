package community

import "sort"

// Graph is an undirected graph represented as an adjacency list.
type Graph struct {
	Nodes map[string]struct{}
	Edges map[string][]string // node -> list of neighbors (bidirectional)
}

// BuildGraph constructs an undirected Graph from flat node and edge lists.
// Edges are stored bidirectionally. Self-loops are ignored.
func BuildGraph(nodes []string, edges [][2]string) *Graph {
	g := &Graph{
		Nodes: make(map[string]struct{}, len(nodes)),
		Edges: make(map[string][]string, len(nodes)),
	}
	for _, n := range nodes {
		g.Nodes[n] = struct{}{}
		if _, ok := g.Edges[n]; !ok {
			g.Edges[n] = nil
		}
	}
	// Deduplicate edges
	type edgeKey struct{ a, b string }
	seen := make(map[edgeKey]bool)
	for _, e := range edges {
		a, b := e[0], e[1]
		if a == b {
			continue
		}
		// canonical order
		lo, hi := a, b
		if lo > hi {
			lo, hi = hi, lo
		}
		k := edgeKey{lo, hi}
		if seen[k] {
			continue
		}
		seen[k] = true
		g.Edges[a] = append(g.Edges[a], b)
		g.Edges[b] = append(g.Edges[b], a)
		// Ensure both nodes are registered
		g.Nodes[a] = struct{}{}
		g.Nodes[b] = struct{}{}
		if _, ok := g.Edges[b]; !ok {
			g.Edges[b] = nil
		}
	}
	return g
}

// sortedNodes returns graph nodes in deterministic sorted order.
func sortedNodes(g *Graph) []string {
	nodes := make([]string, 0, len(g.Nodes))
	for n := range g.Nodes {
		nodes = append(nodes, n)
	}
	sort.Strings(nodes)
	return nodes
}

// findIsolates returns nodes with degree == 0, sorted.
func findIsolates(g *Graph) []string {
	var isolates []string
	for n := range g.Nodes {
		if len(g.Edges[n]) == 0 {
			isolates = append(isolates, n)
		}
	}
	sort.Strings(isolates)
	return isolates
}

// subgraph returns a new Graph containing only the given nodes and the
// edges between them.
func subgraph(g *Graph, nodes []string) *Graph {
	nodeSet := make(map[string]struct{}, len(nodes))
	for _, n := range nodes {
		nodeSet[n] = struct{}{}
	}
	sg := &Graph{
		Nodes: nodeSet,
		Edges: make(map[string][]string, len(nodes)),
	}
	for _, n := range nodes {
		for _, nb := range g.Edges[n] {
			if _, ok := nodeSet[nb]; ok {
				sg.Edges[n] = append(sg.Edges[n], nb)
			}
		}
	}
	return sg
}

// hasEdges returns true if the graph contains at least one edge.
func hasEdges(g *Graph) bool {
	for _, neighbors := range g.Edges {
		if len(neighbors) > 0 {
			return true
		}
	}
	return false
}
