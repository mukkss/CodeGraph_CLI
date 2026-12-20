package unit

import (
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

// edgeTargets returns target_qualified for every edge whose source_qualified matches.
func edgeTargets(t *testing.T, source string) []string {
	t.Helper()
	db, err := store.DB()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(`SELECT target_qualified FROM edges WHERE source_qualified = ?`, source)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func TestStoreResolve_NoBareEdgesReturnsZero(t *testing.T) {
	testutil.StoreWorkspace(t)

	n, err := store.ResolveBareEdges()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("resolved = %d; want 0", n)
	}
}

func TestStoreResolve_UniqueNameResolvesAcrossFiles(t *testing.T) {
	testutil.StoreWorkspace(t)

	if err := store.SaveFileResults("a/main.go", "go", "h1",
		[]parser.Symbol{storeSym("Run", parser.KindFunction, 1, "")},
		[]parser.Call{{Caller: "Run", Callee: "Remote"}}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFileResults("b/remote.go", "go", "h2",
		[]parser.Symbol{storeSym("Remote", parser.KindFunction, 1, "")}, nil); err != nil {
		t.Fatal(err)
	}

	n, err := store.ResolveBareEdges()
	if err != nil {
		t.Fatalf("ResolveBareEdges: %v", err)
	}
	if n < 1 {
		t.Errorf("resolved = %d; want >= 1", n)
	}
	got := edgeTargets(t, "a/main.go::Run")
	if len(got) != 1 || got[0] != "b/remote.go::Remote" {
		t.Errorf("target after resolve = %v; want [b/remote.go::Remote]", got)
	}
}

func TestStoreResolve_AmbiguousNameLeftUnresolved(t *testing.T) {
	testutil.StoreWorkspace(t)

	// Two candidates in unrelated directories: no same-file or same-dir match.
	if err := store.SaveFileResults("app/main.go", "go", "h",
		[]parser.Symbol{storeSym("Run", parser.KindFunction, 1, "")},
		[]parser.Call{{Caller: "Run", Callee: "Util"}}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFileResults("x/util.go", "go", "h",
		[]parser.Symbol{storeSym("Util", parser.KindFunction, 1, "")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFileResults("y/util.go", "go", "h",
		[]parser.Symbol{storeSym("Util", parser.KindFunction, 1, "")}, nil); err != nil {
		t.Fatal(err)
	}

	if _, err := store.ResolveBareEdges(); err != nil {
		t.Fatal(err)
	}
	got := edgeTargets(t, "app/main.go::Run")
	if len(got) != 1 || got[0] != "Util" {
		t.Errorf("ambiguous target = %v; want it left bare [Util]", got)
	}
}

func TestStoreResolve_PrefersSameFile(t *testing.T) {
	testutil.StoreWorkspace(t)

	if err := store.SaveFileResults("pkg/a.go", "go", "h",
		[]parser.Symbol{
			storeSym("Run", parser.KindFunction, 1, ""),
			storeSym("Helper", parser.KindFunction, 5, ""),
		},
		[]parser.Call{{Caller: "Run", Callee: "Helper"}}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFileResults("other/b.go", "go", "h",
		[]parser.Symbol{storeSym("Helper", parser.KindFunction, 1, "")}, nil); err != nil {
		t.Fatal(err)
	}

	// Edge is already qualified (same file), so resolution must not change it.
	got := edgeTargets(t, "pkg/a.go::Run")
	if len(got) != 1 || got[0] != "pkg/a.go::Helper" {
		t.Errorf("same-file target = %v; want [pkg/a.go::Helper]", got)
	}
}

func TestStoreResolve_PrefersSameDirectoryWhenAmbiguous(t *testing.T) {
	testutil.StoreWorkspace(t)

	// Caller's bare callee exists in two places; only one shares the caller's directory.
	if err := store.SaveFileResults("pkg/a.go", "go", "h",
		[]parser.Symbol{storeSym("Run", parser.KindFunction, 1, "")},
		[]parser.Call{{Caller: "Run", Callee: "Load"}}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFileResults("pkg/loader.go", "go", "h",
		[]parser.Symbol{storeSym("Load", parser.KindFunction, 1, "")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFileResults("elsewhere/loader.go", "go", "h",
		[]parser.Symbol{storeSym("Load", parser.KindFunction, 1, "")}, nil); err != nil {
		t.Fatal(err)
	}

	if _, err := store.ResolveBareEdges(); err != nil {
		t.Fatal(err)
	}
	got := edgeTargets(t, "pkg/a.go::Run")
	if len(got) != 1 || got[0] != "pkg/loader.go::Load" {
		t.Errorf("same-dir target = %v; want [pkg/loader.go::Load]", got)
	}
}

func TestStoreResolve_UnknownCalleeStaysBare(t *testing.T) {
	testutil.StoreWorkspace(t)

	if err := store.SaveFileResults("a.go", "go", "h",
		[]parser.Symbol{storeSym("Run", parser.KindFunction, 1, "")},
		[]parser.Call{{Caller: "Run", Callee: "fmt.Println"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ResolveBareEdges(); err != nil {
		t.Fatal(err)
	}
	got := edgeTargets(t, "a.go::Run")
	if len(got) != 1 || got[0] != "fmt.Println" {
		t.Errorf("unknown callee = %v; want it left as [fmt.Println]", got)
	}
}
