package unit

import (
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

func mustUpsertFile(t *testing.T, path, lang, hash string) {
	t.Helper()
	if err := store.UpsertFile(path, lang, hash); err != nil {
		t.Fatalf("UpsertFile(%s): %v", path, err)
	}
}

func TestStoreSymbols_InsertAndList(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "pkg/a.go", "go", "h")

	if err := store.InsertSymbol("pkg/a.go", "Serve", "function", 12, 12, 0, 20, 1, "pkg/a.go::Serve", ""); err != nil {
		t.Fatalf("InsertSymbol: %v", err)
	}

	syms, err := store.ListSymbols()
	if err != nil {
		t.Fatalf("ListSymbols: %v", err)
	}
	if len(syms) != 1 {
		t.Fatalf("expected 1 symbol, got %d", len(syms))
	}
	want := store.Symbol{
		Kind: "function", Name: "Serve", Path: "pkg/a.go", Line: 12,
		StartLine: 12, StartCol: 0, EndLine: 20, EndCol: 1,
		QualifiedName: "pkg/a.go::Serve", ParentName: "",
	}
	if syms[0] != want {
		t.Errorf("symbol mismatch:\n got  %+v\n want %+v", syms[0], want)
	}
}

func TestStoreSymbols_InsertForUnknownFileIsNoop(t *testing.T) {
	testutil.StoreWorkspace(t)

	// InsertSymbol uses INSERT ... SELECT FROM files WHERE path = ?, so an
	// unindexed path silently inserts nothing and returns no error.
	if err := store.InsertSymbol("missing.go", "X", "function", 1, 1, 0, 1, 0, "missing.go::X", ""); err != nil {
		t.Fatalf("InsertSymbol: %v", err)
	}
	syms, err := store.ListSymbols()
	if err != nil {
		t.Fatal(err)
	}
	if len(syms) != 0 {
		t.Errorf("expected no symbols, got %d", len(syms))
	}
}

func TestStoreSymbols_ListOrderedByPathThenLine(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "b.go", "go", "h")
	mustUpsertFile(t, "a.go", "go", "h")

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(store.InsertSymbol("b.go", "B1", "function", 1, 1, 0, 1, 0, "b.go::B1", ""))
	must(store.InsertSymbol("a.go", "A2", "function", 9, 9, 0, 9, 0, "a.go::A2", ""))
	must(store.InsertSymbol("a.go", "A1", "function", 3, 3, 0, 3, 0, "a.go::A1", ""))

	syms, err := store.ListSymbols()
	must(err)
	got := []string{}
	for _, s := range syms {
		got = append(got, s.Name)
	}
	want := []string{"A1", "A2", "B1"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("position %d: got %s, want %s (full: %v)", i, got[i], want[i], got)
		}
	}
}

func TestStoreSymbols_ClearSymbolsForFileOnlyAffectsThatFile(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "a.go", "go", "h")
	mustUpsertFile(t, "b.go", "go", "h")
	_ = store.InsertSymbol("a.go", "A", "function", 1, 1, 0, 1, 0, "a.go::A", "")
	_ = store.InsertSymbol("b.go", "B", "function", 1, 1, 0, 1, 0, "b.go::B", "")

	if err := store.ClearSymbolsForFile("a.go"); err != nil {
		t.Fatalf("ClearSymbolsForFile: %v", err)
	}
	syms, _ := store.ListSymbols()
	if len(syms) != 1 || syms[0].Name != "B" {
		t.Errorf("expected only B to remain, got %+v", syms)
	}
}

func TestStoreSymbols_SymbolExists(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "a.go", "go", "h")
	_ = store.InsertSymbol("a.go", "Present", "function", 1, 1, 0, 1, 0, "a.go::Present", "")

	ok, err := store.SymbolExists("Present")
	if err != nil || !ok {
		t.Errorf("SymbolExists(Present) = %v, %v; want true, nil", ok, err)
	}
	ok, err = store.SymbolExists("Absent")
	if err != nil || ok {
		t.Errorf("SymbolExists(Absent) = %v, %v; want false, nil", ok, err)
	}
}

func TestStoreSymbols_GetFilesForSymbols(t *testing.T) {
	testutil.StoreWorkspace(t)
	mustUpsertFile(t, "a.go", "go", "h")
	mustUpsertFile(t, "b.go", "go", "h")
	_ = store.InsertSymbol("a.go", "Shared", "function", 1, 1, 0, 1, 0, "a.go::Shared", "")
	_ = store.InsertSymbol("b.go", "Shared", "function", 1, 1, 0, 1, 0, "b.go::Shared", "")
	_ = store.InsertSymbol("b.go", "OnlyB", "function", 2, 2, 0, 2, 0, "b.go::OnlyB", "")

	if got, err := store.GetFilesForSymbols(nil); err != nil || got != nil {
		t.Errorf("empty input: got %v, %v; want nil, nil", got, err)
	}

	got, err := store.GetFilesForSymbols([]string{"Shared", "OnlyB", "Nope"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 distinct files, got %v", got)
	}
	seen := map[string]bool{}
	for _, p := range got {
		seen[p] = true
	}
	if !seen["b.go"] {
		t.Errorf("expected b.go in results, got %v", got)
	}
}

func TestStoreSymbols_BuildQualifiedName(t *testing.T) {
	cases := []struct {
		path, parent, name, want string
	}{
		{"a.go", "", "Run", "a.go::Run"},
		{"pkg/svc.py", "Service", "start", "pkg/svc.py::Service.start"},
	}
	for _, c := range cases {
		if got := store.BuildQualifiedName(c.path, c.parent, c.name); got != c.want {
			t.Errorf("BuildQualifiedName(%q,%q,%q) = %q, want %q", c.path, c.parent, c.name, got, c.want)
		}
	}
}
