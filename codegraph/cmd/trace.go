package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

var traceJSON bool
var traceDepth int
var traceFull bool
var traceDownstream bool

var traceCmd = &cobra.Command{
	Use:   "trace [symbol]",
	Short: "Trace symbol dependencies and analyze blast radius",
	Long: `Finds every function that calls the given symbol and analyzes the 
potential impact of changing it.

Examples:
  codegraph trace Login          (show direct callers)
  codegraph trace Login --full   (show full impact/blast radius)
  codegraph trace Login --downstream  (show what Login calls)
  codegraph trace Login --depth 3`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		symbol := args[0]

		// 1. Check if database exists
		_, err := store.DB()
		if err != nil {
			return fmt.Errorf("database not found. Have you run 'codegraph init' and 'codegraph build'?")
		}

		// 2. Check if symbol exists
		exists, err := store.SymbolExists(symbol)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("symbol '%s' not found in the graph. Run 'codegraph build' to refresh.", symbol)
		}

		// If --full is set, we use the impact analysis logic (transitive callers + files)
		if traceFull {
			if traceDownstream {
				return fmt.Errorf("--full is currently only supported for upstream tracing (impact analysis)")
			}
			return runImpactAnalysis(symbol)
		}

		if traceDownstream {
			return runDownstreamTrace(symbol)
		}

		// Otherwise, use the callers BFS logic
		return runCallersTrace(symbol)
	},
}

func runCallersTrace(symbol string) error {
	type level struct {
		depth   int
		callers []string
	}

	seen := map[string]bool{symbol: true}
	current := []string{symbol}
	var levels []level
	totalCallers := 0

	for depth := 1; depth <= traceDepth && len(current) > 0; depth++ {
		var nextLevel []string
		for _, sym := range current {
			callers, err := store.GetCallers(sym)
			if err != nil {
				return err
			}
			for _, c := range callers {
				if !seen[c] {
					seen[c] = true
					nextLevel = append(nextLevel, c)
				}
			}
		}
		if len(nextLevel) > 0 {
			levels = append(levels, level{depth: depth, callers: nextLevel})
			totalCallers += len(nextLevel)
		}
		current = nextLevel
	}

	if traceJSON {
		type jsonOutput struct {
			Symbol string `json:"symbol"`
			Total  int    `json:"total_callers"`
			Levels []struct {
				Depth   int      `json:"depth"`
				Callers []string `json:"callers"`
			} `json:"levels"`
		}
		out := jsonOutput{Symbol: symbol, Total: totalCallers}
		for _, l := range levels {
			out.Levels = append(out.Levels, struct {
				Depth   int      `json:"depth"`
				Callers []string `json:"callers"`
			}{l.depth, l.callers})
		}
		data, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	if totalCallers == 0 {
		fmt.Printf("No callers found for '%s'.\n", symbol)
		return nil
	}

	fmt.Printf("Callers of %s (%d)\n", symbol, totalCallers)
	fmt.Println(strings.Repeat("─", 40))

	for _, l := range levels {
		fmt.Printf("\nDepth %d:\n", l.depth)
		for _, c := range l.callers {
			fmt.Printf("  - %s\n", c)
		}
	}
	fmt.Println()
	return nil
}

func runImpactAnalysis(target string) error {
	direct, err := store.GetCallers(target)
	if err != nil {
		return err
	}

	transitive, err := store.GetTransitiveCallers(target)
	if err != nil {
		return err
	}

	directSet := map[string]bool{}
	for _, d := range direct {
		directSet[d] = true
	}
	var indirectOnly []string
	for _, t := range transitive {
		if !directSet[t] {
			indirectOnly = append(indirectOnly, t)
		}
	}

	allSymbols := append(direct, indirectOnly...)
	affectedFiles, _ := store.GetFilesForSymbols(allSymbols)

	if traceJSON {
		type jsonOutput struct {
			Symbol     string   `json:"symbol"`
			Direct     []string `json:"directly_affected"`
			Indirect   []string `json:"transitively_affected"`
			Files      []string `json:"affected_files"`
			TotalSyms  int      `json:"total_symbols"`
			TotalFiles int      `json:"total_files"`
		}
		out := jsonOutput{
			Symbol:     target,
			Direct:     direct,
			Indirect:   indirectOnly,
			Files:      affectedFiles,
			TotalSyms:  len(direct) + len(indirectOnly),
			TotalFiles: len(affectedFiles),
		}
		data, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	fmt.Printf("Impact Analysis: %s\n", target)
	fmt.Println(strings.Repeat("─", 40))

	fmt.Printf("\nDirectly affected (%d):\n", len(direct))
	if len(direct) == 0 {
		fmt.Println("  (none)")
	} else {
		for _, d := range direct {
			fmt.Printf("  - %s\n", d)
		}
	}

	fmt.Printf("\nTransitively affected (%d):\n", len(indirectOnly))
	if len(indirectOnly) == 0 {
		fmt.Println("  (none)")
	} else {
		for _, t := range indirectOnly {
			fmt.Printf("  - %s\n", t)
		}
	}

	total := len(direct) + len(indirectOnly)
	fmt.Printf("\nSummary: %d symbol(s) across %d file(s)\n", total, len(affectedFiles))

	return nil
}

func runDownstreamTrace(symbol string) error {
	type level struct {
		depth   int
		callees []string
	}

	seen := map[string]bool{symbol: true}
	current := []string{symbol}
	var levels []level
	totalCallees := 0

	for depth := 1; depth <= traceDepth && len(current) > 0; depth++ {
		var nextLevel []string
		for _, sym := range current {
			callees, err := store.GetCallees(sym)
			if err != nil {
				return err
			}
			for _, c := range callees {
				if !seen[c] {
					seen[c] = true
					nextLevel = append(nextLevel, c)
				}
			}
		}
		if len(nextLevel) > 0 {
			levels = append(levels, level{depth: depth, callees: nextLevel})
			totalCallees += len(nextLevel)
		}
		current = nextLevel
	}

	if traceJSON {
		type jsonOutput struct {
			Symbol string `json:"symbol"`
			Total  int    `json:"total_callees"`
			Levels []struct {
				Depth   int      `json:"depth"`
				Callees []string `json:"callees"`
			} `json:"levels"`
		}
		out := jsonOutput{Symbol: symbol, Total: totalCallees}
		for _, l := range levels {
			out.Levels = append(out.Levels, struct {
				Depth   int      `json:"depth"`
				Callees []string `json:"callees"`
			}{l.depth, l.callees})
		}
		data, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	if totalCallees == 0 {
		fmt.Printf("No callees found for '%s'.\n", symbol)
		return nil
	}

	fmt.Printf("Callees of %s (%d)\n", symbol, totalCallees)
	fmt.Println(strings.Repeat("─", 40))

	for _, l := range levels {
		fmt.Printf("\nDepth %d:\n", l.depth)
		for _, c := range l.callees {
			fmt.Printf("  - %s\n", c)
		}
	}
	fmt.Println()
	return nil
}

func init() {
	traceCmd.Flags().BoolVar(&traceJSON, "json", false, "Output as JSON")
	traceCmd.Flags().IntVar(&traceDepth, "depth", 1, "Max call depth to traverse")
	traceCmd.Flags().BoolVar(&traceFull, "full", false, "Perform full impact analysis (upstream only)")
	traceCmd.Flags().BoolVar(&traceDownstream, "downstream", false, "Trace what the symbol calls (downstream) instead of who calls it (upstream)")
	rootCmd.AddCommand(traceCmd)
}
