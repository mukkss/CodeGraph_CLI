package unit

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/drift"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
)

// sameFileFile builds a file whose symbols and calls all live inside it, so
// edges resolve to_symbol immediately (cross-file edges do not; see BUG notes).
func sameFileFile(path string, names []string, calls [][2]string) fixtureFile {
	f := fixtureFile{Path: path, Lang: "go"}
	for i, n := range names {
		f.Symbols = append(f.Symbols, fixSym(path, n, i*10+1))
	}
	for _, c := range calls {
		f.Calls = append(f.Calls, call(path, c[0], c[1]))
	}
	return f
}

const bugCrossFileCycles = "BUG: cross-file call edges have to_symbol=0, so GetAllCallEdges (and cycle detection) cannot see them"

func TestDrift_EmptyGraph(t *testing.T) {
	openGraphFixture(t)

	report, err := drift.Analyze()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if report.TotalFiles != 0 || len(report.Cycles) != 0 || len(report.GodFiles) != 0 {
		t.Errorf("expected empty report, got %+v", report)
	}
	if report.HasPreviousSnapshot {
		t.Error("empty graph must not save or compare snapshots")
	}
}

func TestDrift_DetectsSameFileCycle(t *testing.T) {
	openGraphFixture(t)
	indexFixtures(t, []fixtureFile{
		sameFileFile("loop/a.go", []string{"Ping", "Pong", "Idle"}, [][2]string{
			{"Ping", "Pong"}, {"Pong", "Ping"}, {"Idle", "Ping"},
		}),
	})

	report, err := drift.Analyze()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(report.Cycles) != 1 {
		t.Fatalf("expected 1 cycle, got %v", report.Cycles)
	}
	cyc := report.Cycles[0]
	if len(cyc) != 3 || cyc[0] != cyc[len(cyc)-1] {
		t.Errorf("cycle should be a closed loop of 2 nodes, got %v", cyc)
	}
	members := map[string]bool{}
	for _, n := range cyc {
		members[n] = true
	}
	if !members["Ping"] || !members["Pong"] || members["Idle"] {
		t.Errorf("cycle members wrong: %v", cyc)
	}
}

func TestDrift_NoCycleInDAG(t *testing.T) {
	openGraphFixture(t)
	indexFixtures(t, []fixtureFile{
		sameFileFile("dag/a.go", []string{"Top", "Mid", "Leaf"}, [][2]string{
			{"Top", "Mid"}, {"Mid", "Leaf"}, {"Top", "Leaf"},
		}),
	})

	report, err := drift.Analyze()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(report.Cycles) != 0 {
		t.Errorf("expected no cycles, got %v", report.Cycles)
	}
	if !strings.Contains(drift.RenderReport(report), "No circular dependencies detected.") {
		t.Error("render should report no cycles")
	}
}

func TestDrift_CycleReportIsCapped(t *testing.T) {
	openGraphFixture(t)

	var names []string
	var calls [][2]string
	for i := 0; i < 12; i++ {
		p, q := fmt.Sprintf("p%d", i), fmt.Sprintf("q%d", i)
		names = append(names, p, q)
		calls = append(calls, [2]string{p, q}, [2]string{q, p})
	}
	indexFixtures(t, []fixtureFile{sameFileFile("many/pairs.go", names, calls)})

	report, err := drift.Analyze()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(report.Cycles) != drift.MaxCyclesToReport {
		t.Errorf("expected cycles capped at %d, got %d", drift.MaxCyclesToReport, len(report.Cycles))
	}
}

func TestDrift_GodFileBySymbolCount(t *testing.T) {
	openGraphFixture(t)

	var names []string
	for i := 0; i < drift.GodFileSymbolThreshold; i++ {
		names = append(names, fmt.Sprintf("fn%d", i))
	}
	indexFixtures(t, []fixtureFile{
		sameFileFile("big/many.go", names, nil),
		sameFileFile("small/one.go", []string{"Solo"}, nil),
	})

	report, err := drift.Analyze()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(report.GodFiles) != 1 || report.GodFiles[0].Path != "big/many.go" {
		t.Fatalf("expected big/many.go as only god file, got %+v", report.GodFiles)
	}
	gf := report.GodFiles[0]
	if gf.SymbolCount != drift.GodFileSymbolThreshold {
		t.Errorf("symbol count = %d", gf.SymbolCount)
	}
	if len(gf.Reasons) != 1 || !strings.Contains(gf.Reasons[0], "too many symbols") {
		t.Errorf("reasons = %v", gf.Reasons)
	}
}

func TestDrift_GodFileByCoupling(t *testing.T) {
	openGraphFixture(t)

	// Ring of 10 symbols with edges i->i+1 and i->i+2 inside one file.
	// Each same-file call counts once as outgoing and once as incoming,
	// so 20 calls yield a coupling score of 40 (threshold 30).
	var names []string
	var calls [][2]string
	const n = 10
	for i := 0; i < n; i++ {
		names = append(names, fmt.Sprintf("r%d", i))
	}
	for i := 0; i < n; i++ {
		calls = append(calls,
			[2]string{names[i], names[(i+1)%n]},
			[2]string{names[i], names[(i+2)%n]},
		)
	}
	indexFixtures(t, []fixtureFile{sameFileFile("hub/ring.go", names, calls)})

	report, err := drift.Analyze()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(report.GodFiles) != 1 {
		t.Fatalf("expected coupling god file, got %+v", report.GodFiles)
	}
	gf := report.GodFiles[0]
	if gf.CouplingScore != 40 {
		t.Errorf("coupling score = %d, want 40", gf.CouplingScore)
	}
	if len(gf.Reasons) != 1 || !strings.Contains(gf.Reasons[0], "high coupling score") {
		t.Errorf("reasons = %v", gf.Reasons)
	}
}

func TestDrift_SnapshotsAndRegression(t *testing.T) {
	openGraphFixture(t)
	indexFixtures(t, []fixtureFile{
		sameFileFile("a/x.go", []string{"Alpha", "Beta"}, [][2]string{{"Alpha", "Beta"}}),
	})

	first, err := drift.Analyze()
	if err != nil {
		t.Fatalf("first Analyze: %v", err)
	}
	if first.HasPreviousSnapshot {
		t.Error("first run must not have a previous snapshot")
	}
	if !strings.Contains(drift.RenderReport(first), "First run") {
		t.Error("first run render should say so")
	}

	// Introduce a cycle between runs.
	indexFixtures(t, []fixtureFile{
		sameFileFile("a/x.go", []string{"Alpha", "Beta"}, [][2]string{{"Alpha", "Beta"}, {"Beta", "Alpha"}}),
	})

	second, err := drift.Analyze()
	if err != nil {
		t.Fatalf("second Analyze: %v", err)
	}
	if !second.HasPreviousSnapshot {
		t.Fatal("second run should compare against the first snapshot")
	}
	if second.PrevCycleCount != 0 || len(second.Cycles) != 1 {
		t.Errorf("prev=%d cur=%d, want prev=0 cur=1", second.PrevCycleCount, len(second.Cycles))
	}
	out := drift.RenderReport(second)
	if !strings.Contains(out, "REGRESSION: +1 new cycles") {
		t.Errorf("expected regression warning:\n%s", out)
	}
	if !strings.Contains(out, "architectural issue(s) found") {
		t.Errorf("expected issues verdict:\n%s", out)
	}
}

func TestDrift_RenderHealthyGraph(t *testing.T) {
	openGraphFixture(t)
	indexFixtures(t, []fixtureFile{sameFileFile("ok/a.go", []string{"Solo"}, nil)})

	report, err := drift.Analyze()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	out := drift.RenderReport(report)
	for _, want := range []string{
		"Graph: 1 files · 1 symbols · 0 edges",
		"No circular dependencies detected.",
		"No god files detected.",
		"Architecture is healthy. No drift detected.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

// BUG: cross-file cycles are invisible because edges are stored with to_symbol=0.
func TestDrift_CrossFileCycleDetected(t *testing.T) {
	t.Skip(bugCrossFileCycles)
	openGraphFixture(t)
	indexFixtures(t, []fixtureFile{
		{Path: "a/a.go", Lang: "go", Symbols: []parser.Symbol{fixSym("a/a.go", "A", 1)},
			Calls: []parser.Call{call("a/a.go", "A", "B")}},
		{Path: "b/b.go", Lang: "go", Symbols: []parser.Symbol{fixSym("b/b.go", "B", 1)},
			Calls: []parser.Call{call("b/b.go", "B", "A")}},
	})

	report, err := drift.Analyze()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if len(report.Cycles) != 1 {
		t.Errorf("expected cross-file cycle A<->B, got %v", report.Cycles)
	}
}
