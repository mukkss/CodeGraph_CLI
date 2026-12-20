package unit_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/cmd"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/diffimpact"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

type fakeLookup struct {
	direct     map[string][]string
	transitive map[string][]string
}

func (f fakeLookup) Callers(name string) ([]string, error)           { return f.direct[name], nil }
func (f fakeLookup) TransitiveCallers(name string) ([]string, error) { return f.transitive[name], nil }

func TestParseNameOnly(t *testing.T) {
	out := "a.go\n\n  sub/b.go  \r\na.go\nsub\\c.go\n"
	got := diffimpact.ParseNameOnly(out)
	want := []string{"a.go", "sub/b.go", "sub/c.go"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseNameOnly = %v, want %v", got, want)
	}
}

func TestParseNameOnlyEmpty(t *testing.T) {
	if got := diffimpact.ParseNameOnly(""); len(got) != 0 {
		t.Fatalf("expected no files, got %v", got)
	}
}

func TestComputeChangedSymbolsAndCallers(t *testing.T) {
	symbols := []diffimpact.SymbolRef{
		{Name: "Foo", QualifiedName: "a.go::Foo", Path: "a.go", Kind: "function"},
		{Name: "Bar", QualifiedName: "b.go::Bar", Path: "b.go", Kind: "function"},
		{Name: "Baz", QualifiedName: "c.go::Baz", Path: "c.go", Kind: "function"},
	}
	lookup := fakeLookup{
		direct:     map[string][]string{"Foo": {"Bar"}},
		transitive: map[string][]string{"Foo": {"Bar", "Baz"}},
	}

	r := diffimpact.Compute([]string{"a.go", "README.md"}, symbols, lookup)

	if !reflect.DeepEqual(r.ChangedFiles, []string{"README.md", "a.go"}) {
		t.Errorf("ChangedFiles = %v", r.ChangedFiles)
	}
	if !reflect.DeepEqual(r.IndexedFiles, []string{"a.go"}) {
		t.Errorf("IndexedFiles = %v", r.IndexedFiles)
	}
	if len(r.ChangedSymbols) != 1 || r.ChangedSymbols[0].Name != "Foo" {
		t.Errorf("ChangedSymbols = %+v", r.ChangedSymbols)
	}
	if !reflect.DeepEqual(r.DirectCallers, []string{"Bar"}) {
		t.Errorf("DirectCallers = %v", r.DirectCallers)
	}
	// Bar is already direct, so only Baz is transitive-only.
	if !reflect.DeepEqual(r.TransitiveCallers, []string{"Baz"}) {
		t.Errorf("TransitiveCallers = %v", r.TransitiveCallers)
	}
	if !reflect.DeepEqual(r.AffectedFiles, []string{"b.go", "c.go"}) {
		t.Errorf("AffectedFiles = %v", r.AffectedFiles)
	}
	s := r.Summary()
	if s.ChangedFiles != 2 || s.IndexedFiles != 1 || s.ChangedSymbols != 1 ||
		s.DirectCallers != 1 || s.TransitiveCallers != 1 || s.AffectedFiles != 2 {
		t.Errorf("Summary = %+v", s)
	}
}

func TestComputeExcludesChangedSymbolsFromCallers(t *testing.T) {
	symbols := []diffimpact.SymbolRef{
		{Name: "Foo", Path: "a.go"},
		{Name: "Bar", Path: "a.go"},
	}
	lookup := fakeLookup{
		direct:     map[string][]string{"Foo": {"Bar"}},
		transitive: map[string][]string{"Foo": {"Bar"}},
	}
	r := diffimpact.Compute([]string{"a.go"}, symbols, lookup)
	if len(r.DirectCallers) != 0 || len(r.TransitiveCallers) != 0 {
		t.Errorf("changed symbols should not appear as callers: direct=%v transitive=%v",
			r.DirectCallers, r.TransitiveCallers)
	}
}

func TestComputeNoChanges(t *testing.T) {
	r := diffimpact.Compute(nil, nil, fakeLookup{})
	if s := r.Summary(); s != (diffimpact.Summary{}) {
		t.Errorf("expected zero summary, got %+v", s)
	}
}

func TestRenderTextContainsSections(t *testing.T) {
	r := diffimpact.Compute([]string{"a.go"},
		[]diffimpact.SymbolRef{{Name: "Foo", Path: "a.go"}},
		fakeLookup{direct: map[string][]string{"Foo": {"Bar"}}})
	out := diffimpact.RenderText(r, "main")
	for _, want := range []string{"main", "Changed files", "Changed symbols", "Direct callers", "Summary", "a.go", "Foo", "Bar"} {
		if !strings.Contains(out, want) {
			t.Errorf("text output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderJSON(t *testing.T) {
	r := diffimpact.Compute([]string{"a.go"},
		[]diffimpact.SymbolRef{{Name: "Foo", Path: "a.go"}},
		fakeLookup{direct: map[string][]string{"Foo": {"Bar"}}})
	data, err := diffimpact.RenderJSON(r, "main")
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, data)
	}
	for _, k := range []string{"base", "changed_files", "changed_symbols", "direct_callers", "transitive_callers", "affected_files", "summary"} {
		if _, ok := decoded[k]; !ok {
			t.Errorf("JSON missing key %q: %s", k, data)
		}
	}
}

// TestIntegrationDiffImpact builds a real git repo and index in a temp dir,
// changes a function on a branch and checks that the diff report finds the
// changed symbol and its caller.
func TestIntegrationDiffImpact(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		store.Reset()
		_ = os.Chdir(wd)
	})

	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		c.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	git("init", "-q")
	writeFile(t, filepath.Join(dir, "lib.go"), "package main\n\nfunc Helper() int {\n\treturn 1\n}\n")
	writeFile(t, filepath.Join(dir, "main.go"), "package main\n\nfunc Run() int {\n\treturn Helper()\n}\n\nfunc main() {\n\tRun()\n}\n")
	git("add", ".")
	git("commit", "-q", "-m", "base")
	writeFile(t, filepath.Join(dir, "lib.go"), "package main\n\nfunc Helper() int {\n\treturn 2\n}\n")
	git("commit", "-q", "-am", "change helper")

	if _, err := config.CreateDefault(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InitDB(cfg.DBPath); err != nil {
		t.Fatal(err)
	}
	store.Reset()

	root := cmd.GetRootCmd()
	root.SetArgs([]string{"build"})
	if err := root.Execute(); err != nil {
		t.Fatalf("build: %v", err)
	}
	store.Reset()

	r, err := diffimpact.Analyze(".", "HEAD~1", false)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if !reflect.DeepEqual(r.ChangedFiles, []string{"lib.go"}) {
		t.Fatalf("ChangedFiles = %v", r.ChangedFiles)
	}
	foundHelper := false
	for _, s := range r.ChangedSymbols {
		if s.Name == "Helper" {
			foundHelper = true
		}
	}
	if !foundHelper {
		t.Fatalf("expected Helper in ChangedSymbols, got %+v", r.ChangedSymbols)
	}
	if !contains(r.DirectCallers, "Run") {
		t.Errorf("expected Run among DirectCallers, got %v", r.DirectCallers)
	}
	if !contains(r.AffectedFiles, "main.go") {
		t.Errorf("expected main.go among AffectedFiles, got %v", r.AffectedFiles)
	}

	if _, err := diffimpact.Analyze(".", "no-such-ref", false); err == nil {
		t.Error("expected error for unknown base ref")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
