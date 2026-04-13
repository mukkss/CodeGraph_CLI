package cmd

import (
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/internal/scanner"
	"github.com/mukkss/CodeGraph_CLI/internal/store"
	"github.com/mukkss/CodeGraph_CLI/internal/logger"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Incrementally build repository graph",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger.Log.Info().Msg("starting build")

		files, err := scanner.Scan(".")
		if err != nil {
			return err
		}

		current := map[string]string{} // path -> hash

		for _, f := range files {
			current[f.Path] = f.Hash
		}

		// deleted file detection
		indexed, err := store.GetIndexedPaths()
		if err != nil {
			return err
		}

		deleted := 0

		for _, path := range indexed {
			if _, ok := current[path]; !ok {
				if err := store.DeleteFile(path); err != nil {
					return err
				}
				deleted++
			}
		}

		updated := 0
		skipped := 0

		_ = store.ClearEdges()

		for _, f := range files {

			oldHash, err := store.GetFileHash(f.Path)
			if err != nil {
				return err
			}

			if oldHash == f.Hash {
				skipped++
				continue
			}

			updated++

			if err := store.UpsertFile(
				f.Path,
				f.Language,
				f.Hash,
			); err != nil {
				return err
			}

			_ = store.ClearSymbolsForFile(f.Path)

			if f.Language == "go" {

				symbols, _ := scanner.ExtractGoSymbols(f.Path)

				for _, s := range symbols {
					_ = store.InsertSymbol(
						f.Path,
						s.Name,
						s.Kind,
						s.Line,
					)
				}

				calls, _ := scanner.ExtractGoCalls(f.Path)

				for _, c := range calls {
					_ = store.InsertCallEdge(
						c.Caller,
						c.Callee,
					)
				}
			}
		}

		fmt.Printf("Scanned %d files\n", len(files))
		fmt.Printf("Updated %d files\n", updated)
		fmt.Printf("Skipped %d unchanged files\n", skipped)
		fmt.Printf("Deleted %d stale files\n", deleted)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}