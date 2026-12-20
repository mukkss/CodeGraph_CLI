// Package deadcode reports symbols that nothing in the indexed graph refers to.
//
// Analysis is best effort. It works on the call/reference edges captured at
// build time, so it cannot see dynamic dispatch (interface or virtual calls
// resolved at runtime), reflection, string-based lookup (plugins, DI
// containers, route tables), or uses from code outside the indexed tree.
package deadcode

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// Options controls which symbols are candidates for the report.
type Options struct {
	// IncludeExported reports exported symbols (leading uppercase) too.
	IncludeExported bool
}

// Finding is one symbol with no inbound references.
type Finding struct {
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	Line          int    `json:"line"`
	QualifiedName string `json:"qualified_name"`
}

// FileGroup holds the findings for one file, ordered by line.
type FileGroup struct {
	Path    string    `json:"path"`
	Symbols []Finding `json:"symbols"`
}

// Report is the full dead-code result, grouped by file and sorted by path.
type Report struct {
	Files []FileGroup
	Total int
}

// candidateKinds are the symbol kinds emitted by the adapters that can be dead.
// Imports and modules are containers or bindings, not code that gets called.
var candidateKinds = map[string]bool{
	"function":  true,
	"method":    true,
	"class":     true,
	"struct":    true,
	"interface": true,
}

// Find loads symbols and edges from the store and runs Analyze.
func Find(opts Options) (Report, error) {
	symbols, err := store.ListSymbols()
	if err != nil {
		return Report{}, fmt.Errorf("loading symbols: %w", err)
	}
	refs, err := store.ListReferenceEdges()
	if err != nil {
		return Report{}, fmt.Errorf("loading edges: %w", err)
	}
	return Analyze(symbols, refs, opts), nil
}

// Analyze returns the symbols that have no inbound reference.
//
// A symbol counts as referenced when an edge from a different symbol targets
// its qualified name, or targets its bare name (best-effort, for unresolved
// edges). Self-edges (recursion) do not count as a use.
//
// Entry points (main, init, Test*/Benchmark*/Example*, test_*), symbols
// declared in test files, and exported symbols (unless IncludeExported) are
// never reported.
func Analyze(symbols []store.Symbol, refs []store.ReferenceEdge, opts Options) Report {
	refQN := make(map[string]bool)
	refBare := make(map[string]bool)
	for _, r := range refs {
		if r.TargetQN == "" || r.SourceQN == r.TargetQN {
			continue
		}
		refQN[r.TargetQN] = true
		refBare[bareName(r.TargetQN)] = true
	}

	byFile := make(map[string][]Finding)
	total := 0
	for _, s := range symbols {
		if !candidateKinds[s.Kind] || isTestFile(s.Path) || isEntryPoint(s.Name) {
			continue
		}
		if !opts.IncludeExported && isExported(s.Name) {
			continue
		}
		qn := s.QualifiedName
		if qn == "" {
			qn = s.Path + "::" + s.Name
		}
		if refQN[qn] || refBare[s.Name] {
			continue
		}
		byFile[s.Path] = append(byFile[s.Path], Finding{
			Name:          s.Name,
			Kind:          s.Kind,
			Line:          s.Line,
			QualifiedName: qn,
		})
		total++
	}

	report := Report{Total: total}
	for path, findings := range byFile {
		sort.SliceStable(findings, func(i, j int) bool { return findings[i].Line < findings[j].Line })
		report.Files = append(report.Files, FileGroup{Path: path, Symbols: findings})
	}
	sort.Slice(report.Files, func(i, j int) bool { return report.Files[i].Path < report.Files[j].Path })
	return report
}

// RenderText prints the report grouped by file.
func RenderText(r Report) string {
	if r.Total == 0 {
		return "No dead code found.\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Found %d unreferenced symbol(s) in %d file(s):\n", r.Total, len(r.Files))
	for _, f := range r.Files {
		fmt.Fprintf(&b, "\n%s\n", f.Path)
		for _, s := range f.Symbols {
			fmt.Fprintf(&b, "  L%-5d %-10s %s\n", s.Line, s.Kind, s.Name)
		}
	}
	return b.String()
}

// RenderJSON prints the report as {"total": n, "files": [{"path", "symbols": [...]}]}.
func RenderJSON(r Report) ([]byte, error) {
	files := r.Files
	if files == nil {
		files = []FileGroup{}
	}
	for i := range files {
		if files[i].Symbols == nil {
			files[i].Symbols = []Finding{}
		}
	}
	return json.MarshalIndent(struct {
		Total int         `json:"total"`
		Files []FileGroup `json:"files"`
	}{Total: r.Total, Files: files}, "", "  ")
}

// bareName strips the path and any parent qualifier from a qualified name.
// "lib/x.go::Type.Method" -> "Method", "helper" -> "helper".
func bareName(qn string) string {
	if i := strings.LastIndex(qn, "::"); i >= 0 {
		qn = qn[i+2:]
	}
	if i := strings.LastIndex(qn, "."); i >= 0 && i < len(qn)-1 {
		qn = qn[i+1:]
	}
	return qn
}

func isExported(name string) bool {
	for _, r := range name {
		return unicode.IsUpper(r)
	}
	return false
}

func isEntryPoint(name string) bool {
	switch name {
	case "main", "init":
		return true
	}
	if strings.HasPrefix(name, "test_") {
		return true
	}
	for _, p := range []string{"Test", "Benchmark", "Example"} {
		if strings.HasPrefix(name, p) && (len(name) == len(p) || !unicode.IsLower(rune(name[len(p)]))) {
			return true
		}
	}
	return false
}

// isTestFile recognises common test file layouts across languages.
func isTestFile(path string) bool {
	p := strings.ReplaceAll(path, "\\", "/")
	base := p[strings.LastIndex(p, "/")+1:]
	lower := strings.ToLower(base)
	switch {
	case strings.HasSuffix(lower, "_test.go"),
		strings.HasSuffix(lower, "_test.py"),
		strings.HasPrefix(lower, "test_"),
		strings.Contains(lower, ".test."),
		strings.Contains(lower, ".spec."),
		strings.HasSuffix(lower, "test.java"),
		strings.HasSuffix(lower, "tests.java"),
		strings.HasSuffix(lower, "_spec.rb"):
		return true
	}
	for _, dir := range []string{"/test/", "/tests/", "/__tests__/", "/spec/"} {
		if strings.Contains("/"+p, dir) {
			return true
		}
	}
	return false
}
