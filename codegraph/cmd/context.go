package cmd

import (
	"fmt"

	ctx "github.com/mukkss/CodeGraph_CLI/codegraph/internal/context"
	"github.com/spf13/cobra"
)

var contextCmd = &cobra.Command{
	Use:   "context [task]",
	Short: "Generate AI-ready minimal context for a task",
	Long: `Analyzes the repository graph and returns only the files and symbols
relevant to your task — minimizing token usage for AI assistants.

Examples:
  codegraph context "fix login bug"
  codegraph context "refactor database layer"
  codegraph context "add tests for auth"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := ctx.Generate(args[0], "auto")
		if err != nil {
			return err
		}

		fmt.Println(result.Summary)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(contextCmd)
}
