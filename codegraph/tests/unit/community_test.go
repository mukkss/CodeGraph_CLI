package unit

import (
	"reflect"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/community"
)

func TestEmptyGraph(t *testing.T) {
	// Note: g.Nodes is a map[string]struct{}, g.Edges is map[string][]string
	// Since the Graph struct fields are public, we can initialize it directly.
	g := &community.Graph{
		Nodes: map[string]struct{}{},
		Edges: map[string][]string{},
	}
	result := community.DetectCommunities(g)
	if len(result) != 0 {
		t.Errorf("expected empty map, got %v", result)
	}
}

func TestNoEdges(t *testing.T) {
	g := community.BuildGraph([]string{"a", "b", "c"}, nil)
	result := community.DetectCommunities(g)
	if len(result) != 3 {
		t.Errorf("expected 3 communities, got %d", len(result))
	}
	for _, nodes := range result {
		if len(nodes) != 1 {
			t.Errorf("expected each community to have 1 node, got %v", nodes)
		}
	}
}

func TestSimpleConnectedGraph(t *testing.T) {
	// Triangle: a-b-c all connected → should be 1 community
	g := community.BuildGraph(
		[]string{"a", "b", "c"},
		[][2]string{{"a", "b"}, {"b", "c"}, {"a", "c"}},
	)
	result := community.DetectCommunities(g)
	// All 3 in one community
	if _, ok := result[0]; !ok {
		t.Fatal("expected community 0 to exist")
	}
	if len(result[0]) != 3 {
		t.Errorf("expected 3 nodes in community 0, got %d: %v", len(result[0]), result[0])
	}
}

func TestTwoClusters(t *testing.T) {
	// Two triangles connected by a single bridge edge
	// Cluster A: a1, a2, a3 (fully connected)
	// Cluster B: b1, b2, b3 (fully connected)
	// Bridge: a1-b1
	nodes := []string{"a1", "a2", "a3", "b1", "b2", "b3"}
	edges := [][2]string{
		{"a1", "a2"}, {"a2", "a3"}, {"a1", "a3"}, // cluster A
		{"b1", "b2"}, {"b2", "b3"}, {"b1", "b3"}, // cluster B
		{"a1", "b1"}, // bridge
	}
	g := community.BuildGraph(nodes, edges)
	result := community.DetectCommunities(g)
	// Should detect 2 communities
	if len(result) != 2 {
		t.Errorf("expected 2 communities, got %d: %v", len(result), result)
	}
	// Community 0 must be the largest (or tied)
	if len(result[0]) < len(result[1]) {
		t.Errorf("community 0 should be >= community 1 in size")
	}
}

func TestIsolates(t *testing.T) {
	// a-b connected, c is isolated
	g := community.BuildGraph(
		[]string{"a", "b", "c"},
		[][2]string{{"a", "b"}},
	)
	result := community.DetectCommunities(g)
	// Should have 2 communities: {a,b} and {c}
	if len(result) != 2 {
		t.Errorf("expected 2 communities, got %d: %v", len(result), result)
	}
	if len(result[0]) != 2 {
		t.Errorf("expected largest community to have 2 nodes, got %v", result[0])
	}
}

func TestCohesionScore(t *testing.T) {
	// Triangle: perfect cohesion (all possible edges exist)
	g := community.BuildGraph(
		[]string{"a", "b", "c"},
		[][2]string{{"a", "b"}, {"b", "c"}, {"a", "c"}},
	)
	score := community.CohesionScore(g, []string{"a", "b", "c"})
	if score != 1.0 {
		t.Errorf("expected cohesion 1.0 for triangle, got %.2f", score)
	}

	// Path graph a-b-c: 2 edges out of 3 possible = 0.67
	g2 := community.BuildGraph(
		[]string{"a", "b", "c"},
		[][2]string{{"a", "b"}, {"b", "c"}},
	)
	score2 := community.CohesionScore(g2, []string{"a", "b", "c"})
	if score2 != 0.67 {
		t.Errorf("expected cohesion 0.67 for path, got %.2f", score2)
	}

	// Single node
	score3 := community.CohesionScore(g, []string{"a"})
	if score3 != 1.0 {
		t.Errorf("expected cohesion 1.0 for single node, got %.2f", score3)
	}
}

func TestScoreAll(t *testing.T) {
	g := community.BuildGraph(
		[]string{"a", "b", "c"},
		[][2]string{{"a", "b"}, {"b", "c"}, {"a", "c"}},
	)
	communities := map[int][]string{
		0: {"a", "b", "c"},
		1: {"b"},
	}
	scores := community.ScoreAll(g, communities)
	if !reflect.DeepEqual(scores, map[int]float64{0: 1.0, 1: 1.0}) {
		t.Errorf("unexpected scores: %v", scores)
	}
}

func TestDeterminism(t *testing.T) {
	nodes := []string{"n1", "n2", "n3", "n4", "n5", "n6"}
	edges := [][2]string{
		{"n1", "n2"}, {"n2", "n3"}, {"n1", "n3"},
		{"n4", "n5"}, {"n5", "n6"}, {"n4", "n6"},
		{"n3", "n4"},
	}
	g := community.BuildGraph(nodes, edges)
	r1 := community.DetectCommunities(g)
	r2 := community.DetectCommunities(g)
	if !reflect.DeepEqual(r1, r2) {
		t.Errorf("non-deterministic output:\nrun1: %v\nrun2: %v", r1, r2)
	}
}

func TestBuildGraph(t *testing.T) {
	g := community.BuildGraph([]string{"a", "b"}, [][2]string{{"a", "b"}, {"a", "b"}}) // duplicate edge
	if len(g.Edges["a"]) != 1 {
		t.Errorf("expected deduplication: got %v", g.Edges["a"])
	}
}
