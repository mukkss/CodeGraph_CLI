package cmd

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/mcp"
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Auto-configure MCP for your AI IDE",
	Long:  "Generates a .mcp.json file in the current directory, pointing your AI IDE (Cursor, Claude Code, Antigravity, Windsurf, etc.) to the CodeGraph MCP server.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return mcp.Install()
	},
}

func init() {
	rootCmd.AddCommand(installCmd)
}
