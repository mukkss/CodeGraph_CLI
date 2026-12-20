package unit

import (
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/export"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

func TestBuildVisGraph_Correctness(t *testing.T) {
	// Setup mock data
	symbols := []store.Symbol{
		{Name: "auth.Login", Kind: "function", Path: "auth.go"},
		{Name: "db.Query", Kind: "function", Path: "db.go"},
		{Name: "main.Run", Kind: "function", Path: "main.go"},
	}
	
	// main.Run calls auth.Login and db.Query
	// auth.Login calls db.Query
	edges := [][2]string{
		{"main.Run", "auth.Login"},
		{"main.Run", "db.Query"},
		{"auth.Login", "db.Query"},
	}
	
	// Mock community detection result
	communities := map[int][]string{
		0: {"main.Run"},
		1: {"auth.Login", "db.Query"},
	}

	nodes, visEdges, legend := export.BuildVisGraph(symbols, edges, communities)

	// 1. Verify Node Count
	if len(nodes) != 3 {
		t.Errorf("expected 3 nodes, got %d", len(nodes))
	}

	// 2. Verify Degrees
	// main.Run: 2 out (degree 2)
	// auth.Login: 1 in, 1 out (degree 2)
	// db.Query: 2 in (degree 2)
	// All should have degree 2 in this undirected representation for viz
	for _, n := range nodes {
		if n.Degree != 2 {
			t.Errorf("expected degree 2 for %s, got %d", n.ID, n.Degree)
		}
	}

	// 3. Verify Community Colors
	// n1 and n2 should have same color (CID 1), n0 different (CID 0)
	nodeMap := make(map[string]export.VisNode)
	for _, n := range nodes {
		nodeMap[n.ID] = n
	}
	
	if nodeMap["auth.Login"].Color != nodeMap["db.Query"].Color {
		t.Error("nodes in same community should have same color")
	}
	if nodeMap["main.Run"].Color == nodeMap["auth.Login"].Color {
		t.Error("nodes in different communities should have different colors")
	}

	// 4. Verify Legend
	if len(legend) != 2 {
		t.Errorf("expected 2 legend entries, got %d", len(legend))
	}
	if legend[0].Count != 1 || legend[1].Count != 2 {
		t.Errorf("incorrect legend counts: %v", legend)
	}

	// 5. Verify Edges
	if len(visEdges) != 3 {
		t.Errorf("expected 3 vis edges, got %d", len(visEdges))
	}
}
