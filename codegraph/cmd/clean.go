package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var cleanForce bool

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove all files created by 'codegraph init'",
	Long: `Deletes the following targets if present:

  .codegraph/       config, database, logs and state
  .codegraph.yaml   legacy root config file
  .mcp.json         MCP client config written by 'codegraph install'

All indexed graph data will be lost. Run 'codegraph init' again to start fresh.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		targets := []string{".codegraph", ".codegraph.yaml", ".mcp.json"}

		// Check which targets actually exist
		var present []string
		for _, t := range targets {
			if _, err := os.Stat(t); err == nil {
				present = append(present, t)
			}
		}

		if len(present) == 0 {
			fmt.Println("Nothing to clean — codegraph has not been initialized here.")
			return nil
		}

		// Prompt for confirmation unless --force
		if !cleanForce {
			fmt.Println("The following will be permanently deleted:")
			for _, p := range present {
				fmt.Printf("  %s\n", p)
			}
			fmt.Print("\nProceed? [y/N] ")

			scanner := bufio.NewScanner(os.Stdin)
			scanner.Scan()
			answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
			if answer != "y" && answer != "yes" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		// Delete targets
		for _, t := range present {
			if err := os.RemoveAll(t); err != nil {
				return fmt.Errorf("failed to remove %s: %w", t, err)
			}
			fmt.Printf("Removed %s\n", t)
		}

		fmt.Println("\nclean complete. Run 'codegraph init' to reinitialize.")
		return nil
	},
}

func init() {
	cleanCmd.Flags().BoolVarP(&cleanForce, "force", "f", false, "Skip confirmation prompt")
	rootCmd.AddCommand(cleanCmd)
}
