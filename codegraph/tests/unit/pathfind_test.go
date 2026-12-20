package unit

import (
	"errors"
	"reflect"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/pathfind"
)

func edges(pairs ...string) []pathfind.Edge {
	var out []pathfind.Edge
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, pathfind.Edge{From: pairs[i], To: pairs[i+1]})
	}
	return out
}

func TestPathFind_DirectEdge(t *testing.T) {
	got, err := pathfind.Find([]string{"A", "B"}, edges("A", "B"), "A", "B", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"A", "B"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPathFind_MultiHop(t *testing.T) {
	nodes := []string{"A", "B", "C", "D"}
	got, err := pathfind.Find(nodes, edges("A", "B", "B", "C", "C", "D"), "A", "D", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"A", "B", "C", "D"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPathFind_ShortestWins(t *testing.T) {
	nodes := []string{"A", "B", "C", "D"}
	got, err := pathfind.Find(nodes, edges("A", "B", "B", "C", "C", "D", "A", "D"), "A", "D", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"A", "D"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want shortest %v", got, want)
	}
}

func TestPathFind_NoPathDirected(t *testing.T) {
	_, err := pathfind.Find([]string{"A", "B"}, edges("A", "B"), "B", "A", false)
	if !errors.Is(err, pathfind.ErrNoPath) {
		t.Fatalf("expected ErrNoPath, got %v", err)
	}
}

func TestPathFind_UndirectedFindsReversePath(t *testing.T) {
	got, err := pathfind.Find([]string{"A", "B", "C"}, edges("A", "B", "C", "B"), "A", "C", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"A", "B", "C"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPathFind_NoPathDisconnected(t *testing.T) {
	_, err := pathfind.Find([]string{"A", "B", "C"}, edges("A", "B"), "A", "C", true)
	if !errors.Is(err, pathfind.ErrNoPath) {
		t.Fatalf("expected ErrNoPath, got %v", err)
	}
}

func TestPathFind_SameNode(t *testing.T) {
	got, err := pathfind.Find([]string{"A"}, nil, "A", "A", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"A"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPathFind_UnknownSymbol(t *testing.T) {
	nodes := []string{"A", "B"}
	if _, err := pathfind.Find(nodes, edges("A", "B"), "A", "Missing", false); !errors.Is(err, pathfind.ErrUnknownSymbol) {
		t.Fatalf("expected ErrUnknownSymbol for target, got %v", err)
	}
	if _, err := pathfind.Find(nodes, edges("A", "B"), "Missing", "B", false); !errors.Is(err, pathfind.ErrUnknownSymbol) {
		t.Fatalf("expected ErrUnknownSymbol for source, got %v", err)
	}
}

func TestPathFind_Cycle(t *testing.T) {
	nodes := []string{"A", "B", "C", "D"}
	// A -> B -> C -> A is a cycle; D is reachable only through it.
	es := edges("A", "B", "B", "C", "C", "A", "C", "D")
	got, err := pathfind.Find(nodes, es, "A", "D", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"A", "B", "C", "D"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if _, err := pathfind.Find(nodes, es, "D", "A", false); !errors.Is(err, pathfind.ErrNoPath) {
		t.Fatalf("expected ErrNoPath from D to A, got %v", err)
	}
}

func TestPathFind_SelfLoopTerminates(t *testing.T) {
	_, err := pathfind.Find([]string{"A", "B"}, edges("A", "A"), "A", "B", true)
	if !errors.Is(err, pathfind.ErrNoPath) {
		t.Fatalf("expected ErrNoPath, got %v", err)
	}
}
