package cmd

import (
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/security"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan for structural security vulnerabilities",
	Long: `Analyzes the call graph to detect if sensitive symbols (sinks) are reachable 
from entry points without passing through authentication barriers (guards).

Configurations for 'sensitive_patterns' and 'auth_patterns' can be modified 
in .codegraph/config.yaml.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		report, err := security.Scan()
		if err != nil {
			return err
		}

		fmt.Print(security.RenderReport(report))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
