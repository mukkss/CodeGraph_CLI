package cmd

import (
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

var queryCmd = &cobra.Command{
	Use:    "query",
	Short:  "Advanced graph queries (subcommands: files, symbols, callers, callees)",
	Hidden: true, // internal/debug — use top-level commands instead
	Long: `Low-level graph query subcommands for scripting and debugging.

For everyday use, prefer the top-level commands:
  codegraph callers <symbol>
  codegraph impact <symbol>`,
}

var queryFilesCmd = &cobra.Command{
	Use:   "files",
	Short: "List indexed files",
	RunE: func(cmd *cobra.Command, args []string) error {
		files, err := store.ListFiles()
		if err != nil {
			return err
		}

		for _, f := range files {
			fmt.Printf("%-12s %s\n", f.Language, f.Path)
		}

		return nil
	},
}

var querySymbolsCmd = &cobra.Command{
	Use:   "symbols",
	Short: "List extracted symbols",
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := store.ListSymbols()
		if err != nil {
			return err
		}

		for _, s := range db {
			fmt.Printf("%-10s %-20s %s:%d\n",
				s.Kind, s.Name, s.Path, s.Line)
		}

		return nil
	},
}
var queryCallersCmd = &cobra.Command{
	Use:   "callers [symbol]",
	Short: "List callers of a symbol",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		items, err := store.GetCallers(args[0])
		if err != nil {
			return err
		}
		for _, x := range items {
			fmt.Println(x)
		}
		return nil
	},
}

var queryCalleesCmd = &cobra.Command{
	Use:   "callees [symbol]",
	Short: "List callees of a symbol",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		items, err := store.GetCallees(args[0])
		if err != nil {
			return err
		}
		for _, x := range items {
			fmt.Println(x)
		}
		return nil
	},
}

func init() {
	queryCmd.AddCommand(queryFilesCmd)
	rootCmd.AddCommand(queryCmd)
	queryCmd.AddCommand(querySymbolsCmd)
	queryCmd.AddCommand(queryCallersCmd)
	queryCmd.AddCommand(queryCalleesCmd)
}
