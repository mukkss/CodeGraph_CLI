package store

import "github.com/mukkss/CodeGraph_CLI/codegraph/internal/pathfind"

// PathGraph is the call graph in the form the pathfind package consumes,
// plus a first-definition location per bare symbol name for display.
type PathGraph struct {
	Nodes     []string
	Edges     []pathfind.Edge
	Locations map[string]Symbol
}

// LoadPathGraph builds a PathGraph from the indexed symbols and CALLS edges.
func LoadPathGraph() (*PathGraph, error) {
	symbols, err := ListSymbols()
	if err != nil {
		return nil, err
	}
	g := &PathGraph{Locations: make(map[string]Symbol, len(symbols))}
	for _, s := range symbols {
		// Symbols are keyed by bare name; keep the first definition for location output.
		if _, ok := g.Locations[s.Name]; !ok {
			g.Locations[s.Name] = s
			g.Nodes = append(g.Nodes, s.Name)
		}
	}

	rawEdges, err := GetAllEdges()
	if err != nil {
		return nil, err
	}
	g.Edges = make([]pathfind.Edge, 0, len(rawEdges))
	for _, e := range rawEdges {
		g.Edges = append(g.Edges, pathfind.Edge{From: e[0], To: e[1]})
	}
	return g, nil
}
