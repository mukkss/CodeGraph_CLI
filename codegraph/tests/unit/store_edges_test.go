package unit

import (
	"sort"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

func sorted(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// seedChain indexes a.go with functions A -> B -> C via SaveFileResults so
// that edges carry qualified names (as the real indexer writes them).
func seedChain(t *testing.T, extra ...parser.Call) {
	t.Helper()
	calls := append([]parser.Call{
		{Caller: "A", Callee: "B"},
		{Caller: "B", Callee: "C"},
	}, extra...)
	if err := store.SaveFileResults("a.go", "go", "h",
		[]parser.Symbol{
			storeSym("A", parser.KindFunction, 1, ""),
			storeSym("B", parser.KindFunction, 2, ""),
			storeSym("C", parser.KindFunction, 3, ""),
		}, calls); err != nil {
		t.Fatal(err)
	}
}

func TestStoreEdges_InsertCallEdgeAndCallerCallee(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t)

	callees, err := store.GetCallees("A")
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(callees, []string{"B"}) {
		t.Errorf("GetCallees(A) = %v; want [B]", callees)
	}

	callers, err := store.GetCallers("C")
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(callers, []string{"B"}) {
		t.Errorf("GetCallers(C) = %v; want [B]", callers)
	}
}

func TestStoreEdges_InsertCallEdgeUnknownSymbolIsNoop(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t)

	// INSERT ... SELECT with no matching symbol inserts nothing and no error.
	if err := store.InsertCallEdge("A", "Missing"); err != nil {
		t.Fatalf("InsertCallEdge: %v", err)
	}
	edges, _ := store.GetAllEdges()
	if len(edges) != 2 {
		t.Errorf("expected 2 edges (no new edge), got %d", len(edges))
	}
}

func TestStoreEdges_GetCallersUnknownIsEmpty(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t)

	got, err := store.GetCallers("Nobody")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("expected no callers, got %v", got)
	}
}

func TestStoreEdges_ClearEdges(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t)

	if err := store.ClearEdges(); err != nil {
		t.Fatal(err)
	}
	edges, _ := store.GetAllEdges()
	if len(edges) != 0 {
		t.Errorf("expected no edges after ClearEdges, got %v", edges)
	}
	// Symbols must be untouched.
	syms, _ := store.ListSymbols()
	if len(syms) != 3 {
		t.Errorf("ClearEdges must not delete symbols, have %d", len(syms))
	}
}

func TestStoreEdges_GetAllEdgesAndCallEdges(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t)

	edges, err := store.GetAllEdges()
	if err != nil {
		t.Fatal(err)
	}
	if len(edges) != 2 {
		t.Fatalf("GetAllEdges returned %d, want 2", len(edges))
	}

	callEdges, err := store.GetAllCallEdges()
	if err != nil {
		t.Fatal(err)
	}
	got := map[[2]string]bool{}
	for _, e := range callEdges {
		got[[2]string{e.Caller, e.Callee}] = true
	}
	if !got[[2]string{"A", "B"}] || !got[[2]string{"B", "C"}] {
		t.Errorf("GetAllCallEdges = %v; want A->B and B->C", callEdges)
	}
}

func TestStoreEdges_TransitiveCallersLegacyChain(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "a.go", "go", "h")
	// Bare-name edges only (no qualified names on symbols), so the legacy BFS
	// path is exercised.
	for _, n := range []string{"A", "B", "C"} {
		if err := store.InsertSymbol("a.go", n, "function", 1, 1, 0, 1, 0, "", ""); err != nil {
			t.Fatal(err)
		}
	}
	_ = store.InsertCallEdge("A", "B")
	_ = store.InsertCallEdge("B", "C")

	got, err := store.GetTransitiveCallers("C")
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(sorted(got), []string{"A", "B"}) {
		t.Errorf("GetTransitiveCallers(C) = %v; want [A B]", got)
	}
}

func TestStoreEdges_TransitiveCallersQualifiedCTE(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t)

	got, err := store.GetTransitiveCallers("C")
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(sorted(got), []string{"A", "B"}) {
		t.Errorf("GetTransitiveCallers(C) = %v; want [A B]", got)
	}
}

func TestStoreEdges_TransitiveCallersExcludesSeedOnCycle(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t, parser.Call{Caller: "C", Callee: "A"}) // closes the cycle A->B->C->A

	got, err := store.GetTransitiveCallers("A")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range got {
		if n == "A" {
			t.Errorf("seed symbol must not appear in its own callers: %v", got)
		}
	}
}

func TestStoreEdges_GetTransitiveCallersQNDepthLimit(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t)

	// Depth 1 reaches only the direct caller B of C (qualified name).
	got, err := store.GetTransitiveCallersQN("a.go::C", 1)
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(sorted(got), []string{"a.go::B"}) {
		t.Errorf("depth 1 = %v; want [a.go::B]", got)
	}

	// Unknown seed yields nothing rather than an error.
	got, err = store.GetTransitiveCallersQN("a.go::Nope", 2)
	if err != nil || got != nil {
		t.Errorf("unknown seed = %v, %v; want nil, nil", got, err)
	}
}

func TestStoreEdges_GetFileDependencies(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "a.go", "go", "h")
	mustUpsertFile(t, "b.go", "go", "h")
	// Edges carrying qualified names are what GetFileDependencies reads.
	db, err := store.DB()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO edges(from_symbol, to_symbol, type, source_qualified, target_qualified, kind)
		VALUES (0, 0, 'CALLS', 'a.go::Run', 'b.go::Helper', 'CALLS')`); err != nil {
		t.Fatal(err)
	}

	deps, err := store.GetFileDependencies("a.go")
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(deps, []string{"b.go::Helper"}) {
		t.Errorf("GetFileDependencies(a.go) = %v; want [b.go::Helper]", deps)
	}
	deps, _ = store.GetFileDependencies("b.go")
	if len(deps) != 0 {
		t.Errorf("GetFileDependencies(b.go) = %v; want none", deps)
	}
}

func TestStoreEdges_GetFileCouplingScores(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t) // all three symbols are in a.go; A->B and B->C are internal

	mustUpsertFile(t, "b.go", "go", "h")
	_ = store.InsertSymbol("b.go", "D", "function", 1, 1, 0, 1, 0, "b.go::D", "")
	_ = store.InsertCallEdge("D", "A") // incoming to a.go, outgoing from b.go

	scores, err := store.GetFileCouplingScores()
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]struct{ in, out, total int }{}
	for _, s := range scores {
		byPath[s.Path] = struct{ in, out, total int }{s.IncomingCalls, s.OutgoingCalls, s.CouplingScore}
	}
	// a.go: incoming = B (to B) + C (to C) + A (from D) = 3 edges touching it as target
	// The query counts edges per target file for incoming and per source file for outgoing.
	if got := byPath["a.go"]; got.in != 3 || got.out != 2 {
		t.Errorf("a.go in/out = %d/%d; want 3/2 (got %+v)", got.in, got.out, got)
	}
	if got := byPath["b.go"]; got.in != 0 || got.out != 1 || got.total != 1 {
		t.Errorf("b.go = %+v; want in=0 out=1 total=1", got)
	}
}

func TestStoreEdges_GetStatsAndGraphStats(t *testing.T) {
	testutil.StoreWorkspace(t)
	seedChain(t)

	f, s, e, err := store.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if f != 1 || s != 3 || e != 2 {
		t.Errorf("GetStats = %d files, %d symbols, %d edges; want 1,3,2", f, s, e)
	}

	f, s, e, err = store.GetGraphStats()
	if err != nil {
		t.Fatal(err)
	}
	if f != 1 || s != 3 || e != 2 {
		t.Errorf("GetGraphStats = %d,%d,%d; want 1,3,2", f, s, e)
	}
}
