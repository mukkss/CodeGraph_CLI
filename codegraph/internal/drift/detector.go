package drift

import (
	"fmt"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// --- Thresholds ---

const (
	GodFileSymbolThreshold  = 20  // symbols per file
	GodFileCouplingThreshold = 30  // total incoming + outgoing calls
	MaxCyclesToReport       = 10  // cap on reported cycles
)

// --- Result types ---

type CyclePath []string // ordered list of symbol names forming a cycle

type GodFile struct {
	Path          string
	SymbolCount   int
	CouplingScore int
	Reasons       []string
}

type CouplingRegression struct {
	Path         string
	PrevScore    int
	CurrentScore int
	Delta        int
}

type DriftReport struct {
	// Cycles detected in the call graph
	Cycles []CyclePath

	// Files that are overly large or tightly coupled
	GodFiles []GodFile

	// Coupling regressions since last snapshot
	Regressions []CouplingRegression

	// Summary stats
	TotalFiles   int
	TotalSymbols int
	TotalEdges   int

	// Previous snapshot for comparison (may be zero if first run)
	HasPreviousSnapshot bool
	PrevGodFileCount    int
	PrevCycleCount      int
	PrevCreatedAt       string
}

// Analyze runs all drift detection checks and returns a report.
func Analyze() (*DriftReport, error) {
	report := &DriftReport{}

	// --- 1. Graph stats ---
	files, symbols, edges, err := store.GetGraphStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get graph stats: %w", err)
	}
	report.TotalFiles = files
	report.TotalSymbols = symbols
	report.TotalEdges = edges

	if files == 0 {
		return report, nil
	}

	// --- 2. Cycle detection ---
	cycles, err := detectCycles()
	if err != nil {
		return nil, fmt.Errorf("failed to detect cycles: %w", err)
	}
	report.Cycles = cycles

	// --- 3. God file detection ---
	godFiles, err := detectGodFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to detect god files: %w", err)
	}
	report.GodFiles = godFiles

	// --- 4. Load previous snapshot for regression comparison ---
	prevFiles, _, _, prevGodCount, prevCycles, prevAt, snapErr := store.GetLastSnapshot()
	if snapErr == nil && prevFiles > 0 {
		report.HasPreviousSnapshot = true
		report.PrevGodFileCount = prevGodCount
		report.PrevCycleCount = prevCycles
		report.PrevCreatedAt = prevAt
	}

	// --- 5. Save current snapshot ---
	_ = store.SaveSnapshot(files, symbols, edges, len(godFiles), len(cycles))

	return report, nil
}

// --- Cycle detection using iterative DFS ---

func detectCycles() ([]CyclePath, error) {
	edges, err := store.GetAllCallEdges()
	if err != nil {
		return nil, err
	}

	// Build adjacency list
	adj := map[string][]string{}
	for _, e := range edges {
		if e.Caller != e.Callee { // skip self-loops
			adj[e.Caller] = append(adj[e.Caller], e.Callee)
		}
	}

	visited := map[string]bool{}
	inStack := map[string]bool{}
	var cycles []CyclePath

	var dfs func(node string, path []string)
	dfs = func(node string, path []string) {
		if len(cycles) >= MaxCyclesToReport {
			return
		}

		visited[node] = true
		inStack[node] = true
		path = append(path, node)

		for _, neighbor := range adj[node] {
			if !visited[neighbor] {
				dfs(neighbor, path)
			} else if inStack[neighbor] {
				// Found a cycle — extract it
				cycle := extractCycle(path, neighbor)
				if !isDuplicateCycle(cycles, cycle) {
					cycles = append(cycles, cycle)
				}
			}
		}

		inStack[node] = false
	}

	for node := range adj {
		if !visited[node] {
			dfs(node, nil)
		}
	}

	return cycles, nil
}

// extractCycle slices path from the repeated node to the end.
func extractCycle(path []string, start string) CyclePath {
	for i, n := range path {
		if n == start {
			cycle := make(CyclePath, len(path)-i+1)
			copy(cycle, path[i:])
			cycle[len(cycle)-1] = start // close the loop
			return cycle
		}
	}
	return append(CyclePath(nil), start)
}

// isDuplicateCycle checks if an equivalent cycle already exists.
func isDuplicateCycle(existing []CyclePath, candidate CyclePath) bool {
	if len(candidate) == 0 {
		return true
	}
	key := strings.Join(candidate, "→")
	for _, c := range existing {
		if strings.Join(c, "→") == key {
			return true
		}
	}
	return false
}

// --- God file detection ---

func detectGodFiles() ([]GodFile, error) {
	symCounts, err := store.GetFileSymbolCounts()
	if err != nil {
		return nil, err
	}

	couplingScores, err := store.GetFileCouplingScores()
	if err != nil {
		return nil, err
	}

	// Index coupling by path
	couplingByPath := map[string]int{}
	for _, c := range couplingScores {
		couplingByPath[c.Path] = c.CouplingScore
	}

	var godFiles []GodFile
	for _, f := range symCounts {
		coupling := couplingByPath[f.Path]
		var reasons []string

		if f.SymbolCount >= GodFileSymbolThreshold {
			reasons = append(reasons, fmt.Sprintf("too many symbols (%d ≥ %d)", f.SymbolCount, GodFileSymbolThreshold))
		}
		if coupling >= GodFileCouplingThreshold {
			reasons = append(reasons, fmt.Sprintf("high coupling score (%d ≥ %d)", coupling, GodFileCouplingThreshold))
		}

		if len(reasons) > 0 {
			godFiles = append(godFiles, GodFile{
				Path:          f.Path,
				SymbolCount:   f.SymbolCount,
				CouplingScore: coupling,
				Reasons:       reasons,
			})
		}
	}

	return godFiles, nil
}

// --- Report rendering ---

func RenderReport(r *DriftReport) string {
	var sb strings.Builder

	sb.WriteString("╔══════════════════════════════════════╗\n")
	sb.WriteString("║     CodeGraph Architectural Drift    ║\n")
	sb.WriteString("╚══════════════════════════════════════╝\n\n")

	sb.WriteString(fmt.Sprintf("Graph: %d files · %d symbols · %d edges\n", r.TotalFiles, r.TotalSymbols, r.TotalEdges))

	if r.HasPreviousSnapshot {
		sb.WriteString(fmt.Sprintf("Comparing against snapshot from %s\n", r.PrevCreatedAt))
	} else {
		sb.WriteString("First run — snapshot saved for future comparisons.\n")
	}

	sb.WriteString("\n")

	// --- Cycles ---
	if len(r.Cycles) == 0 {
		sb.WriteString("✓ No circular dependencies detected.\n")
	} else {
		sb.WriteString(fmt.Sprintf("✗ CIRCULAR DEPENDENCIES (%d found):\n", len(r.Cycles)))
		for i, cycle := range r.Cycles {
			sb.WriteString(fmt.Sprintf("  [%d] %s\n", i+1, strings.Join(cycle, " → ")))
		}

		if r.HasPreviousSnapshot {
			if len(r.Cycles) > r.PrevCycleCount {
				sb.WriteString(fmt.Sprintf("  ⚠ REGRESSION: +%d new cycles since last snapshot!\n", len(r.Cycles)-r.PrevCycleCount))
			} else if len(r.Cycles) < r.PrevCycleCount {
				sb.WriteString(fmt.Sprintf("  ✓ Improved: -%d cycles since last snapshot.\n", r.PrevCycleCount-len(r.Cycles)))
			}
		}
	}

	sb.WriteString("\n")

	// --- God files ---
	if len(r.GodFiles) == 0 {
		sb.WriteString("✓ No god files detected.\n")
	} else {
		sb.WriteString(fmt.Sprintf("✗ GOD FILES (%d found):\n", len(r.GodFiles)))
		for _, gf := range r.GodFiles {
			sb.WriteString(fmt.Sprintf("  %s\n", gf.Path))
			for _, reason := range gf.Reasons {
				sb.WriteString(fmt.Sprintf("    → %s\n", reason))
			}
		}

		if r.HasPreviousSnapshot && len(r.GodFiles) > r.PrevGodFileCount {
			sb.WriteString(fmt.Sprintf("  ⚠ REGRESSION: +%d new god files since last snapshot!\n", len(r.GodFiles)-r.PrevGodFileCount))
		}
	}

	sb.WriteString("\n")

	// --- Summary verdict ---
	issues := len(r.Cycles) + len(r.GodFiles)
	if issues == 0 {
		sb.WriteString("✓ Architecture is healthy. No drift detected.\n")
	} else {
		sb.WriteString(fmt.Sprintf("⚠ %d architectural issue(s) found. Consider refactoring before they compound.\n", issues))
	}

	return sb.String()
}
