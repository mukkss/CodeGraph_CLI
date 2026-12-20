// Package diffimpact maps git-changed files onto the indexed graph and reports
// the impact radius (callers and dependents) of the symbols they contain.
package diffimpact

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// SymbolRef is the subset of an indexed symbol needed for diff analysis.
type SymbolRef struct {
	Name          string `json:"name"`
	QualifiedName string `json:"qualified_name"`
	Kind          string `json:"kind"`
	Path          string `json:"file"`
	Line          int    `json:"line"`
}

// Lookup answers caller queries against the graph. The store-backed
// implementation is used in production; tests supply fakes.
type Lookup interface {
	Callers(name string) ([]string, error)
	TransitiveCallers(name string) ([]string, error)
}

// Summary holds the headline counts of a Report.
type Summary struct {
	ChangedFiles      int `json:"changed_files"`
	IndexedFiles      int `json:"indexed_files"`
	ChangedSymbols    int `json:"changed_symbols"`
	DirectCallers     int `json:"direct_callers"`
	TransitiveCallers int `json:"transitive_callers"`
	AffectedFiles     int `json:"affected_files"`
}

// Report is the result of a diff-aware impact analysis.
type Report struct {
	ChangedFiles      []string    `json:"changed_files"`
	IndexedFiles      []string    `json:"indexed_files"`
	ChangedSymbols    []SymbolRef `json:"changed_symbols"`
	DirectCallers     []string    `json:"direct_callers"`
	TransitiveCallers []string    `json:"transitive_callers"`
	AffectedFiles     []string    `json:"affected_files"`
}

// Summary returns the count summary of the report.
func (r Report) Summary() Summary {
	return Summary{
		ChangedFiles:      len(r.ChangedFiles),
		IndexedFiles:      len(r.IndexedFiles),
		ChangedSymbols:    len(r.ChangedSymbols),
		DirectCallers:     len(r.DirectCallers),
		TransitiveCallers: len(r.TransitiveCallers),
		AffectedFiles:     len(r.AffectedFiles),
	}
}

// ParseNameOnly parses the output of `git diff --name-only`. It trims
// whitespace, normalises Windows separators, drops blanks and duplicates,
// and returns the paths sorted.
func ParseNameOnly(out string) []string {
	seen := map[string]bool{}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		p := strings.TrimSpace(line)
		if p == "" {
			continue
		}
		p = strings.ReplaceAll(p, "\\", "/")
		if seen[p] {
			continue
		}
		seen[p] = true
		files = append(files, p)
	}
	sort.Strings(files)
	return files
}

// ChangedFiles returns the files changed between base and HEAD, paths relative
// to dir (matching the index). When includeWorktree is true, uncommitted
// changes against HEAD and untracked files are added.
func ChangedFiles(dir, base string, includeWorktree bool) ([]string, error) {
	seen := map[string]bool{}
	var all []string
	add := func(files []string) {
		for _, f := range files {
			if !seen[f] {
				seen[f] = true
				all = append(all, f)
			}
		}
	}

	out, err := runGit(dir, "diff", "--name-only", "--relative", base+"...HEAD")
	if err != nil {
		return nil, err
	}
	add(ParseNameOnly(out))

	if includeWorktree {
		out, err := runGit(dir, "diff", "--name-only", "--relative", "HEAD")
		if err != nil {
			return nil, err
		}
		add(ParseNameOnly(out))

		out, err = runGit(dir, "ls-files", "--others", "--exclude-standard")
		if err != nil {
			return nil, err
		}
		add(ParseNameOnly(out))
	}

	sort.Strings(all)
	return all, nil
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return stdout.String(), nil
}

// Compute builds a Report from the changed files, the indexed symbols and a
// caller lookup. Changed symbols are excluded from the caller lists so the
// report only lists code outside the diff that is affected by it.
func Compute(changed []string, symbols []SymbolRef, lookup Lookup) Report {
	changedFiles := append([]string(nil), changed...)
	sort.Strings(changedFiles)

	changedSet := map[string]bool{}
	for _, f := range changedFiles {
		changedSet[f] = true
	}

	indexedSet := map[string]bool{}
	nameToPath := map[string]string{}
	var changedSyms []SymbolRef
	changedNames := map[string]bool{}
	for _, s := range symbols {
		if _, ok := nameToPath[s.Name]; !ok {
			nameToPath[s.Name] = s.Path
		}
		if !changedSet[s.Path] {
			continue
		}
		indexedSet[s.Path] = true
		changedSyms = append(changedSyms, s)
		changedNames[s.Name] = true
	}
	sort.SliceStable(changedSyms, func(i, j int) bool {
		if changedSyms[i].Path != changedSyms[j].Path {
			return changedSyms[i].Path < changedSyms[j].Path
		}
		return changedSyms[i].Line < changedSyms[j].Line
	})

	var names []string
	for n := range changedNames {
		names = append(names, n)
	}
	sort.Strings(names)

	directSet := map[string]bool{}
	transSet := map[string]bool{}
	for _, n := range names {
		if direct, err := lookup.Callers(n); err == nil {
			for _, c := range direct {
				if !changedNames[c] {
					directSet[c] = true
				}
			}
		}
		if trans, err := lookup.TransitiveCallers(n); err == nil {
			for _, c := range trans {
				if !changedNames[c] && !directSet[c] {
					transSet[c] = true
				}
			}
		}
	}
	// A caller found transitively may also be direct for another changed symbol.
	for c := range directSet {
		delete(transSet, c)
	}

	affectedSet := map[string]bool{}
	for _, set := range []map[string]bool{directSet, transSet} {
		for c := range set {
			if p, ok := nameToPath[c]; ok && p != "" {
				affectedSet[p] = true
			}
		}
	}

	return Report{
		ChangedFiles:      changedFiles,
		IndexedFiles:      sortedKeys(indexedSet),
		ChangedSymbols:    changedSyms,
		DirectCallers:     sortedKeys(directSet),
		TransitiveCallers: sortedKeys(transSet),
		AffectedFiles:     sortedKeys(affectedSet),
	}
}

// RenderText returns a human-readable report.
func RenderText(r Report, base string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Diff impact vs %s\n", base))
	sb.WriteString(strings.Repeat("─", 40) + "\n")

	sb.WriteString(fmt.Sprintf("\nChanged files (%d):\n", len(r.ChangedFiles)))
	writeList(&sb, r.ChangedFiles)

	sb.WriteString(fmt.Sprintf("\nChanged symbols (%d):\n", len(r.ChangedSymbols)))
	if len(r.ChangedSymbols) == 0 {
		sb.WriteString("  (none)\n")
	}
	for _, s := range r.ChangedSymbols {
		sb.WriteString(fmt.Sprintf("  - %s %s (%s:%d)\n", s.Kind, s.Name, s.Path, s.Line))
	}

	sb.WriteString(fmt.Sprintf("\nDirect callers (%d):\n", len(r.DirectCallers)))
	writeList(&sb, r.DirectCallers)

	sb.WriteString(fmt.Sprintf("\nTransitive dependents (%d):\n", len(r.TransitiveCallers)))
	writeList(&sb, r.TransitiveCallers)

	sb.WriteString(fmt.Sprintf("\nAffected files (%d):\n", len(r.AffectedFiles)))
	writeList(&sb, r.AffectedFiles)

	s := r.Summary()
	sb.WriteString("\nSummary\n")
	sb.WriteString(fmt.Sprintf("  changed files: %d (indexed: %d)\n", s.ChangedFiles, s.IndexedFiles))
	sb.WriteString(fmt.Sprintf("  changed symbols: %d\n", s.ChangedSymbols))
	sb.WriteString(fmt.Sprintf("  callers: %d direct, %d transitive\n", s.DirectCallers, s.TransitiveCallers))
	sb.WriteString(fmt.Sprintf("  affected files: %d\n", s.AffectedFiles))
	return sb.String()
}

func sortedKeys(set map[string]bool) []string {
	if len(set) == 0 {
		return nil
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func writeList(sb *strings.Builder, items []string) {
	if len(items) == 0 {
		sb.WriteString("  (none)\n")
		return
	}
	for _, it := range items {
		sb.WriteString("  - " + it + "\n")
	}
}

// RenderJSON returns the report as indented JSON.
func RenderJSON(r Report, base string) ([]byte, error) {
	type jsonReport struct {
		Base string `json:"base"`
		Report
		Summary Summary `json:"summary"`
	}
	// Ensure empty slices serialise as [] rather than null.
	out := jsonReport{Base: base, Report: r, Summary: r.Summary()}
	if out.ChangedFiles == nil {
		out.ChangedFiles = []string{}
	}
	if out.IndexedFiles == nil {
		out.IndexedFiles = []string{}
	}
	if out.ChangedSymbols == nil {
		out.ChangedSymbols = []SymbolRef{}
	}
	if out.DirectCallers == nil {
		out.DirectCallers = []string{}
	}
	if out.TransitiveCallers == nil {
		out.TransitiveCallers = []string{}
	}
	if out.AffectedFiles == nil {
		out.AffectedFiles = []string{}
	}
	return json.MarshalIndent(out, "", "  ")
}

// storeLookup adapts the graph store to the Lookup interface, using the same
// queries as get_impact_radius and `trace --full`.
type storeLookup struct{}

func (storeLookup) Callers(name string) ([]string, error) { return store.GetCallersQN(name) }
func (storeLookup) TransitiveCallers(name string) ([]string, error) {
	return store.GetTransitiveCallers(name)
}

// Analyze runs git against dir, then maps the changed files onto the index
// and computes the impact report. The index must already be built.
func Analyze(dir, base string, includeWorktree bool) (Report, error) {
	files, err := ChangedFiles(dir, base, includeWorktree)
	if err != nil {
		return Report{}, err
	}
	syms, err := store.ListSymbols()
	if err != nil {
		return Report{}, fmt.Errorf("load symbols: %w", err)
	}
	refs := make([]SymbolRef, 0, len(syms))
	for _, s := range syms {
		refs = append(refs, SymbolRef{
			Name:          s.Name,
			QualifiedName: s.QualifiedName,
			Kind:          s.Kind,
			Path:          s.Path,
			Line:          s.Line,
		})
	}
	return Compute(files, refs, storeLookup{}), nil
}
