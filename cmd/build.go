package cmd

import (
	"os"
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/internal/scanner"
	"github.com/mukkss/CodeGraph_CLI/internal/store"
	"github.com/mukkss/CodeGraph_CLI/internal/logger"
	"github.com/mukkss/CodeGraph_CLI/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/internal/adapters"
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

		// Initialize parser engine
		engine := parser.NewEngine()
		engine.RegisterAdapter("go", &adapters.GoAdapter{})
		engine.RegisterAdapter("python", &adapters.PythonAdapter{})
		engine.RegisterAdapter("typescript", &adapters.TypeScriptAdapter{})
		engine.RegisterAdapter("javascript", &adapters.TypeScriptAdapter{}) // Use TS adapter for JS too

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

			content, err := os.ReadFile(f.Path)
			if err != nil {
				logger.Log.Warn().Str("path", f.Path).Err(err).Msg("failed to read file")
				continue
			}

			symbols, calls, err := engine.Parse(cmd.Context(), f.Language, f.Path, content)
			if err != nil {
				logger.Log.Warn().Str("path", f.Path).Str("lang", f.Language).Err(err).Msg("failed to parse file")
				continue
			}

			for _, s := range symbols {
				_ = store.InsertSymbol(
					f.Path,
					s.Name,
					string(s.Kind),
					s.Line,
					s.Range.StartLine,
					s.Range.StartCol,
					s.Range.EndLine,
					s.Range.EndCol,
				)
			}

			for _, c := range calls {
				_ = store.InsertCallEdge(
					c.Caller,
					c.Callee,
				)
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