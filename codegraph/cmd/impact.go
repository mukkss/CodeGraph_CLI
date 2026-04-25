package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

var impactJSON bool

var impactCmd = &cobra.Command{
	Use:   "impact [symbol]",
	Short: "Analyze the blast radius of changing a symbol",
	Long: `Shows every symbol directly and transitively affected by changing the given symbol.
Use this before refactoring to understand the full scope of change.

Examples:
  codegraph impact Login
  codegraph impact Login --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]

		direct, err := store.GetCallers(target)
		if err != nil {
			return err
		}

		transitive, err := store.GetTransitiveCallers(target)
		if err != nil {
			return err
		}

		// Deduplicate: transitive includes direct, show only the non-direct in section 2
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

		// Get affected files for summary
		allSymbols := append(direct, indirectOnly...)
		affectedFiles, _ := store.GetFilesForSymbols(allSymbols)

		if impactJSON {
			type jsonOutput struct {
				Symbol    string   `json:"symbol"`
				Direct    []string `json:"directly_affected"`
				Indirect  []string `json:"transitively_affected"`
				Files     []string `json:"affected_files"`
				TotalSyms int      `json:"total_symbols"`
				TotalFiles int     `json:"total_files"`
			}
			out := jsonOutput{
				Symbol:    target,
				Direct:    direct,
				Indirect:  indirectOnly,
				Files:     affectedFiles,
				TotalSyms: len(direct) + len(indirectOnly),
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
	},
}

func init() {
	impactCmd.Flags().BoolVar(&impactJSON, "json", false, "Output as JSON")
	rootCmd.AddCommand(impactCmd)
}