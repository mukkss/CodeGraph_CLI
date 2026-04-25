package cmd

import (
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/drift"
	"github.com/spf13/cobra"
)

var driftCmd = &cobra.Command{
	Use:   "drift",
	Short: "Detect architectural drift in the repository",
	Long: `Analyzes the code graph for architectural health issues:

  • Circular dependencies — call cycles between functions/modules
  • God files — files with too many symbols or excessive coupling
  • Coupling regressions — increases in architectural complexity since the last run

Snapshots are saved after each run for trend tracking over time.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		report, err := drift.Analyze()
		if err != nil {
			return err
		}

		fmt.Print(drift.RenderReport(report))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(driftCmd)
}
