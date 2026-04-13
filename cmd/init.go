package cmd

import (
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/internal/config"
	"github.com/mukkss/CodeGraph_CLI/internal/store"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize codegraph in current repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.CreateDefault(); err != nil {
			return err
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		if err := store.InitDB(cfg.DBPath); err != nil {
			return err
		}

		fmt.Println("codegraph initialized successfully.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
