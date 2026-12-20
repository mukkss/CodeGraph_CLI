package cmd

import (
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/deadcode"
	"github.com/spf13/cobra"
)

var deadcodeJSON bool
var deadcodeIncludeExported bool

var deadcodeCmd = &cobra.Command{
	Use:   "deadcode",
	Short: "List symbols with no inbound call or reference edges",
	Long: `Lists functions, methods, classes, structs and interfaces that nothing in the
indexed graph calls or refers to, grouped by file.

Excluded by default: entry points (main, init, Test*/Benchmark*/Example*, test_*),
symbols in test files, and exported symbols (use --include-exported to show them).

Limitations: this is a static, best-effort report. It cannot see dynamic dispatch,
reflection, string-based lookup (plugins, DI containers, route tables) or callers
outside the indexed tree. Review each finding before deleting code.

Run 'codegraph build' first so the graph is current.`,
	Example: `  codegraph deadcode
  codegraph deadcode --include-exported
  codegraph deadcode --json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		report, err := deadcode.Find(deadcode.Options{IncludeExported: deadcodeIncludeExported})
		if err != nil {
			return fmt.Errorf("dead-code analysis failed (have you run 'codegraph build'?): %w", err)
		}
		if deadcodeJSON {
			b, err := deadcode.RenderJSON(report)
			if err != nil {
				return err
			}
			fmt.Println(string(b))
			return nil
		}
		fmt.Print(deadcode.RenderText(report))
		return nil
	},
}

func init() {
	deadcodeCmd.Flags().BoolVar(&deadcodeIncludeExported, "include-exported", false, "Also report exported (public) symbols")
	deadcodeCmd.Flags().BoolVar(&deadcodeJSON, "json", false, "Print the report as JSON")
	rootCmd.AddCommand(deadcodeCmd)
}
