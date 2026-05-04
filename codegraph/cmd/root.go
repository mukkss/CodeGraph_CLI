package cmd

import (
	"fmt"
	"os"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/logger"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "codegraph",
	Short: "AI-native code intelligence CLI",
	Long: `CodeGraph CLI is an AI-native code intelligence tool that indexes your repository
to provide minimal, high-signal context for AI assistants.

Core Workflow:
  1. init   - Initialize the project
  2. build  - Index files and build the graph
  3. search - Find code via semantic/keyword search
  4. trace  - Analyze symbol dependencies and impact
  5. audit  - Run structural health and security scans
  6. serve  - Start the MCP server for AI IDEs`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		logLevel, _ := cmd.Flags().GetString("log-level")
		logJSON, _ := cmd.Flags().GetBool("log-json")
		logFile, _ := cmd.Flags().GetString("log-file")

		logger.Init(logger.Config{
			Level:      logLevel,
			JSON:       logJSON,
			FileOutput: logFile,
		})
	},
}

func init() {
	rootCmd.PersistentFlags().String("log-level", "info", "logging level (debug, info, warn, error)")
	rootCmd.PersistentFlags().Bool("log-json", false, "output logs in JSON format")
	rootCmd.PersistentFlags().String("log-file", "", "optional log file path")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
func GetRootCmd() *cobra.Command {
	return rootCmd
}
