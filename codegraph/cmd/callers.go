package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

var callersJSON bool
var callersDepth int

var callersCmd = &cobra.Command{
	Use:   "callers [symbol]",
	Short: "List all callers of a symbol",
	Long: `Find every function that calls the given symbol, grouped by call depth.

Use this before changing a function to understand its dependents.

Examples:
  codegraph callers Login
  codegraph callers Login --depth 3
  codegraph callers Login --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		symbol := args[0]

		// BFS by depth level
		type level struct {
			depth   int
			callers []string
		}

		seen := map[string]bool{symbol: true}
		current := []string{symbol}
		var levels []level
		totalCallers := 0

		for depth := 1; depth <= callersDepth && len(current) > 0; depth++ {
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

		if callersJSON {
			type jsonOutput struct {
				Symbol string   `json:"symbol"`
				Total  int      `json:"total_callers"`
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
	},
}

func init() {
	callersCmd.Flags().BoolVar(&callersJSON, "json", false, "Output as JSON")
	callersCmd.Flags().IntVar(&callersDepth, "depth", 3, "Max call depth to traverse")
	rootCmd.AddCommand(callersCmd)
}
