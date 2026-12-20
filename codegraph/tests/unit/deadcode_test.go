package unit

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/deadcode"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

func sym(path, name, kind string, line int) store.Symbol {
	qn := path + "::" + name
	return store.Symbol{Path: path, Name: name, Kind: kind, Line: line, QualifiedName: qn}
}

func ref(src, tgt string) store.ReferenceEdge {
	return store.ReferenceEdge{SourceQN: src, TargetQN: tgt}
}

func findingNames(r deadcode.Report) map[string]bool {
	out := map[string]bool{}
	for _, f := range r.Files {
		for _, s := range f.Symbols {
			out[s.Name] = true
		}
	}
	return out
}

func TestDeadCode_UnusedFunctionReported(t *testing.T) {
	syms := []store.Symbol{sym("lib/util.go", "helper", "function", 3)}
	r := deadcode.Analyze(syms, nil, deadcode.Options{})

	names := findingNames(r)
	if !names["helper"] {
		t.Fatalf("expected unused helper to be reported, got %v", names)
	}
	if r.Total != 1 {
		t.Errorf("expected Total=1, got %d", r.Total)
	}
}

func TestDeadCode_UsedViaCallNotReported(t *testing.T) {
	syms := []store.Symbol{
		sym("main.go", "run", "function", 1),
		sym("lib/util.go", "helper", "function", 3),
	}
	refs := []store.ReferenceEdge{ref("main.go::run", "lib/util.go::helper")}
	r := deadcode.Analyze(syms, refs, deadcode.Options{})

	names := findingNames(r)
	if names["helper"] {
		t.Errorf("helper is called by run and must not be reported")
	}
	// run has no inbound edges and is not an entry point, so it is dead.
	if !names["run"] {
		t.Errorf("expected run (no callers) to be reported")
	}
}

func TestDeadCode_UsedByNameNotReported(t *testing.T) {
	// Best-effort heuristic: a bare-name reference from another place counts.
	syms := []store.Symbol{sym("lib/parse.go", "parseThing", "function", 5)}
	refs := []store.ReferenceEdge{ref("other.go::dispatch", "parseThing")}
	r := deadcode.Analyze(syms, refs, deadcode.Options{})

	if findingNames(r)["parseThing"] {
		t.Errorf("parseThing is referenced by name and must not be reported")
	}
}

func TestDeadCode_SelfRecursionDoesNotCountAsUse(t *testing.T) {
	syms := []store.Symbol{sym("lib/rec.go", "spin", "function", 2)}
	refs := []store.ReferenceEdge{ref("lib/rec.go::spin", "lib/rec.go::spin")}
	r := deadcode.Analyze(syms, refs, deadcode.Options{})

	if !findingNames(r)["spin"] {
		t.Errorf("a function that only calls itself should still be reported")
	}
}

func TestDeadCode_EntryPointsExcluded(t *testing.T) {
	syms := []store.Symbol{
		sym("main.go", "main", "function", 1),
		sym("main.go", "init", "function", 2),
		sym("lib/x.go", "TestParse", "function", 3),
		sym("lib/x.go", "BenchmarkParse", "function", 4),
		sym("tools/t.py", "test_thing", "function", 5),
	}
	r := deadcode.Analyze(syms, nil, deadcode.Options{IncludeExported: true})

	if len(findingNames(r)) != 0 {
		t.Errorf("entry points must be excluded, got %v", findingNames(r))
	}
}

func TestDeadCode_TestFilesExcluded(t *testing.T) {
	syms := []store.Symbol{
		sym("lib/util_test.go", "fixtureHelper", "function", 3),
		sym("tests/test_api.py", "make_client", "function", 4),
		sym("web/button.spec.ts", "mockButton", "function", 6),
	}
	r := deadcode.Analyze(syms, nil, deadcode.Options{})

	if len(findingNames(r)) != 0 {
		t.Errorf("symbols in test files must be excluded, got %v", findingNames(r))
	}
}

func TestDeadCode_ExportedExcludedByDefault(t *testing.T) {
	syms := []store.Symbol{sym("api/server.go", "Serve", "function", 10)}

	def := deadcode.Analyze(syms, nil, deadcode.Options{})
	if findingNames(def)["Serve"] {
		t.Errorf("exported symbol must be excluded by default")
	}

	inc := deadcode.Analyze(syms, nil, deadcode.Options{IncludeExported: true})
	if !findingNames(inc)["Serve"] {
		t.Errorf("exported symbol must be reported with IncludeExported")
	}
}

func TestDeadCode_NonCodeKindsIgnored(t *testing.T) {
	syms := []store.Symbol{
		{Path: "a.go", Name: "fmt", Kind: "import", QualifiedName: "a.go::fmt"},
		{Path: "a.go", Name: "a", Kind: "module", QualifiedName: "a.go::a"},
	}
	r := deadcode.Analyze(syms, nil, deadcode.Options{})
	if r.Total != 0 {
		t.Errorf("import and module symbols must not be reported, got %d", r.Total)
	}
}

func TestDeadCode_GroupedByFileAndSorted(t *testing.T) {
	syms := []store.Symbol{
		sym("b.go", "beta", "function", 9),
		sym("a.go", "gamma", "function", 20),
		sym("a.go", "alpha", "function", 4),
	}
	r := deadcode.Analyze(syms, nil, deadcode.Options{})

	if len(r.Files) != 2 {
		t.Fatalf("expected 2 file groups, got %d", len(r.Files))
	}
	if r.Files[0].Path != "a.go" || r.Files[1].Path != "b.go" {
		t.Errorf("file groups not sorted by path: %s, %s", r.Files[0].Path, r.Files[1].Path)
	}
	if len(r.Files[0].Symbols) != 2 || r.Files[0].Symbols[0].Name != "alpha" {
		t.Errorf("symbols in a.go not sorted by line: %+v", r.Files[0].Symbols)
	}
	if r.Total != 3 {
		t.Errorf("expected Total=3, got %d", r.Total)
	}
}

func TestDeadCode_EmptyGraph(t *testing.T) {
	r := deadcode.Analyze(nil, nil, deadcode.Options{})
	if r.Total != 0 || len(r.Files) != 0 {
		t.Errorf("empty graph must produce empty report, got %+v", r)
	}
	if !strings.Contains(deadcode.RenderText(r), "No dead code") {
		t.Errorf("text render of empty report should say no dead code")
	}
	b, err := deadcode.RenderJSON(r)
	if err != nil {
		t.Fatalf("RenderJSON failed: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("RenderJSON output is not valid JSON: %v", err)
	}
	if decoded["total"] != float64(0) {
		t.Errorf("expected total 0 in JSON, got %v", decoded["total"])
	}
}
