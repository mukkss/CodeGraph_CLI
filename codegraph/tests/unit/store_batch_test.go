package unit

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

func storeSym(name string, kind parser.NodeKind, line int, parent string) parser.Symbol {
	return parser.Symbol{
		Name:       name,
		Kind:       kind,
		Line:       line,
		Range:      parser.Range{StartLine: line, StartCol: 0, EndLine: line + 2, EndCol: 1},
		ParentName: parent,
	}
}

func TestStoreBatch_SaveFileResultsWritesFileSymbolsAndEdges(t *testing.T) {
	testutil.StoreWorkspace(t)

	symbols := []parser.Symbol{
		storeSym("Run", parser.KindFunction, 3, ""),
		storeSym("Helper", parser.KindFunction, 10, ""),
		storeSym("start", parser.KindMethod, 20, "Service"),
	}
	calls := []parser.Call{
		{Caller: "Run", Callee: "Helper", Line: 4, File: "main.go"},
		{Caller: "start", Callee: "Helper", Line: 21, File: "main.go"},
	}

	if err := store.SaveFileResults("main.go", "go", "h1", symbols, calls); err != nil {
		t.Fatalf("SaveFileResults: %v", err)
	}

	if h, _ := store.GetFileHash("main.go"); h != "h1" {
		t.Errorf("hash = %q; want h1", h)
	}

	syms, err := store.ListSymbols()
	if err != nil {
		t.Fatal(err)
	}
	if len(syms) != 3 {
		t.Fatalf("expected 3 symbols, got %d", len(syms))
	}
	byName := map[string]store.Symbol{}
	for _, s := range syms {
		byName[s.Name] = s
	}
	if got := byName["start"]; got.QualifiedName != "main.go::Service.start" || got.ParentName != "Service" || got.Kind != "method" {
		t.Errorf("method symbol = %+v", got)
	}
	if got := byName["Run"]; got.QualifiedName != "main.go::Run" || got.StartLine != 3 || got.EndLine != 5 {
		t.Errorf("function symbol = %+v", got)
	}

	edges, err := store.GetAllEdges()
	if err != nil {
		t.Fatal(err)
	}
	if len(edges) != 2 {
		t.Errorf("expected 2 call edges, got %d (%v)", len(edges), edges)
	}
	callees, _ := store.GetCallees("start")
	if len(callees) != 1 || callees[0] != "Helper" {
		t.Errorf("GetCallees(start) = %v; want [Helper]", callees)
	}
}

func TestStoreBatch_SaveFileResultsStoresQualifiedEdgeNames(t *testing.T) {
	testutil.StoreWorkspace(t)

	symbols := []parser.Symbol{
		storeSym("Run", parser.KindFunction, 1, ""),
		storeSym("Helper", parser.KindFunction, 5, ""),
	}
	calls := []parser.Call{{Caller: "Run", Callee: "Helper"}}
	if err := store.SaveFileResults("main.go", "go", "h", symbols, calls); err != nil {
		t.Fatal(err)
	}

	db, err := store.DB()
	if err != nil {
		t.Fatal(err)
	}
	var src, tgt string
	if err := db.QueryRow(`SELECT source_qualified, target_qualified FROM edges`).Scan(&src, &tgt); err != nil {
		t.Fatal(err)
	}
	if src != "main.go::Run" || tgt != "main.go::Helper" {
		t.Errorf("edge qualified names = (%q, %q); want (main.go::Run, main.go::Helper)", src, tgt)
	}
}

func TestStoreBatch_SaveFileResultsReplacesSymbolsOnResave(t *testing.T) {
	testutil.StoreWorkspace(t)

	first := []parser.Symbol{storeSym("Old", parser.KindFunction, 1, ""), storeSym("Keep", parser.KindFunction, 2, "")}
	if err := store.SaveFileResults("a.go", "go", "h1", first, nil); err != nil {
		t.Fatal(err)
	}
	second := []parser.Symbol{storeSym("Keep", parser.KindFunction, 2, "")}
	if err := store.SaveFileResults("a.go", "go", "h2", second, nil); err != nil {
		t.Fatal(err)
	}

	syms, _ := store.ListSymbols()
	if len(syms) != 1 || syms[0].Name != "Keep" {
		t.Errorf("after resave symbols = %+v; want only Keep", syms)
	}
	if h, _ := store.GetFileHash("a.go"); h != "h2" {
		t.Errorf("hash = %q; want h2", h)
	}
	paths, _ := store.GetIndexedPaths()
	if len(paths) != 1 {
		t.Errorf("resave should not duplicate file row, got %v", paths)
	}
}

func TestStoreBatch_SaveFileResultsSkipsCallWithUnknownCaller(t *testing.T) {
	testutil.StoreWorkspace(t)

	symbols := []parser.Symbol{storeSym("Run", parser.KindFunction, 1, "")}
	calls := []parser.Call{{Caller: "Ghost", Callee: "Run"}}
	if err := store.SaveFileResults("a.go", "go", "h", symbols, calls); err != nil {
		t.Fatal(err)
	}
	edges, _ := store.GetAllEdges()
	if len(edges) != 0 {
		t.Errorf("call with unknown caller should be skipped, got %v", edges)
	}
}

func TestStoreBatch_SaveFileResultsKeepsBareCalleeForCrossFile(t *testing.T) {
	testutil.StoreWorkspace(t)

	symbols := []parser.Symbol{storeSym("Run", parser.KindFunction, 1, "")}
	calls := []parser.Call{{Caller: "Run", Callee: "Remote"}}
	if err := store.SaveFileResults("a.go", "go", "h", symbols, calls); err != nil {
		t.Fatal(err)
	}

	db, _ := store.DB()
	var tgt string
	var toSym int64
	if err := db.QueryRow(`SELECT target_qualified, to_symbol FROM edges`).Scan(&tgt, &toSym); err != nil {
		t.Fatal(err)
	}
	// Unresolved callee is stored as a bare name with to_symbol 0 so that
	// ResolveBareEdges can fix it later.
	if tgt != "Remote" || toSym != 0 {
		t.Errorf("bare edge = (target %q, to_symbol %d); want (Remote, 0)", tgt, toSym)
	}
}

func TestStoreBatch_WithTxCommits(t *testing.T) {
	testutil.StoreWorkspace(t)

	err := store.WithTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO files(path, language, hash) VALUES ('tx.go','go','h')`)
		return err
	})
	if err != nil {
		t.Fatalf("WithTx: %v", err)
	}
	if h, _ := store.GetFileHash("tx.go"); h != "h" {
		t.Errorf("committed row missing, hash = %q", h)
	}
}

func TestStoreBatch_WithTxRollsBackOnError(t *testing.T) {
	testutil.StoreWorkspace(t)

	sentinel := errors.New("boom")
	err := store.WithTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO files(path, language, hash) VALUES ('rb.go','go','h')`); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("WithTx error = %v; want sentinel", err)
	}
	if h, _ := store.GetFileHash("rb.go"); h != "" {
		t.Errorf("rolled-back row should be absent, hash = %q", h)
	}
}
