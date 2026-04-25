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
	Long:  "CodeGraph_CLI indexes repositories and provides minimal high-signal context for AI tools.",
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