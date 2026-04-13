package cmd

import (
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/internal/store"
	"github.com/spf13/cobra"
)

var impactCmd = &cobra.Command{
	Use:   "impact [symbol]",
	Short: "Analyze blast radius of a changed symbol",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]

		direct, err := store.GetCallers(target)
		if err != nil {
			return err
		}

		all, err := store.GetTransitiveCallers(target)
		if err != nil {
			return err
		}

		fmt.Printf("Changed Symbol: %s\n\n", target)

		fmt.Println("Direct Callers:")
		if len(direct) == 0 {
			fmt.Println("- none")
		} else {
			for _, x := range direct {
				fmt.Printf("- %s\n", x)
			}
		}

		fmt.Println("\nTransitive Impact:")
		if len(all) == 0 {
			fmt.Println("- none")
		} else {
			for _, x := range all {
				fmt.Printf("- %s\n", x)
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(impactCmd)
}