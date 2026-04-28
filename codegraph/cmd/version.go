package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is the current version of CodeGraph CLI.
// It is overwritten by GoReleaser during the build process.
var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show build version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("CodeGraph CLI %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}