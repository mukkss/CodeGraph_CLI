// Package pathfind finds shortest paths between symbols in a directed or
// undirected graph. It is pure: callers supply nodes and edges.
package pathfind

import (
	"errors"
	"fmt"
)

// ErrNoPath is returned when no route exists between the two symbols.
var ErrNoPath = errors.New("no path")

// ErrUnknownSymbol is returned when a requested endpoint is not a node in the graph.
var ErrUnknownSymbol = errors.New("unknown symbol")

// Edge is a directed edge from From to To.
type Edge struct {
	From string
	To   string
}

// Find returns the shortest chain of node names from `from` to `to`, inclusive
// of both endpoints. With undirected=false only From->To edges are followed;
// with undirected=true edges may be traversed in either direction.
//
// If from equals to, the single-element path [from] is returned. Unknown
// endpoints yield an error wrapping ErrUnknownSymbol; unreachable targets
// yield ErrNoPath.
func Find(nodes []string, edges []Edge, from, to string, undirected bool) ([]string, error) {
	known := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		known[n] = true
	}
	for _, endpoint := range []string{from, to} {
		if !known[endpoint] {
			return nil, fmt.Errorf("%w: %q", ErrUnknownSymbol, endpoint)
		}
	}
	if from == to {
		return []string{from}, nil
	}

	adj := make(map[string][]string)
	for _, e := range edges {
		adj[e.From] = append(adj[e.From], e.To)
		if undirected {
			adj[e.To] = append(adj[e.To], e.From)
		}
	}

	parent := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range adj[cur] {
			if _, seen := parent[next]; seen {
				continue
			}
			parent[next] = cur
			if next == to {
				return reconstruct(parent, from, to), nil
			}
			queue = append(queue, next)
		}
	}
	return nil, fmt.Errorf("%w from %q to %q", ErrNoPath, from, to)
}

func reconstruct(parent map[string]string, from, to string) []string {
	var rev []string
	for cur := to; ; cur = parent[cur] {
		rev = append(rev, cur)
		if cur == from {
			break
		}
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}
