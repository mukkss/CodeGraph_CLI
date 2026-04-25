package cmd

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/mcp"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server for AI IDE integration",
	Long:  "Starts the CodeGraph MCP (Model Context Protocol) server over stdio. Configure your AI IDE to point to this command for graph-aware context.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return mcp.Serve()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
