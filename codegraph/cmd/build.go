package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/logger"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/scanner"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

// runBuildEngine is the shared incremental parsing engine used by both
// `build` and `update`. When forceAll is true, every file is re-parsed
// regardless of hash (full rebuild). When false, only changed files are
// processed (incremental update).
func runBuildEngine(ctx context.Context, forceAll bool) error {
	start := time.Now()

	files, err := scanner.Scan(".")
	if err != nil {
		return err
	}

	// Build a current path→hash map
	current := map[string]string{}
	for _, f := range files {
		current[f.Path] = f.Hash
	}

	// Delete stale files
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

	// Set up the parser engine
	engine := parser.NewEngine()
	engine.RegisterAdapter("go", &adapters.GoAdapter{})
	engine.RegisterAdapter("python", &adapters.PythonAdapter{})
	engine.RegisterAdapter("typescript", &adapters.TypeScriptAdapter{})
	engine.RegisterAdapter("javascript", &adapters.TypeScriptAdapter{})

	updated := 0
	skipped := 0
	symbolsUpdated := 0

	for _, f := range files {
		oldHash, err := store.GetFileHash(f.Path)
		if err != nil {
			return err
		}

		// Skip unchanged files unless forced
		if !forceAll && oldHash == f.Hash {
			skipped++
			continue
		}

		updated++

		if err := store.UpsertFile(f.Path, f.Language, f.Hash); err != nil {
			return err
		}

		_ = store.ClearSymbolsForFile(f.Path)

		content, err := os.ReadFile(f.Path)
		if err != nil {
			logger.Log.Warn().Str("path", f.Path).Err(err).Msg("failed to read file")
			continue
		}

		symbols, calls, err := engine.Parse(ctx, f.Language, f.Path, content)
		if err != nil {
			logger.Log.Warn().Str("path", f.Path).Str("lang", f.Language).Err(err).Msg("failed to parse file")
			continue
		}

		for _, s := range symbols {
			_ = store.InsertSymbol(f.Path, s.Name, string(s.Kind), s.Line,
				s.Range.StartLine, s.Range.StartCol, s.Range.EndLine, s.Range.EndCol)
			symbolsUpdated++
		}

		for _, c := range calls {
			_ = store.InsertCallEdge(c.Caller, c.Callee)
		}
	}

	elapsed := time.Since(start).Round(time.Millisecond)
	fmt.Printf("Scanned  : %d files\n", len(files))
	fmt.Printf("Updated  : %d  |  Skipped: %d  |  Deleted: %d\n", updated, skipped, deleted)
	fmt.Printf("Symbols  : %d updated\n", symbolsUpdated)
	fmt.Printf("Elapsed  : %s\n", elapsed)

	return nil
}

// build — full rebuild (forces all files regardless of hash)
var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Full rebuild of the repository graph",
	Long: `Parses all source files and rebuilds the complete code graph from scratch.
Use 'update' for faster incremental refreshes after small changes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		logger.Log.Info().Msg("starting full build")
		return runBuildEngine(cmd.Context(), true)
	},
}

// update — incremental refresh (only changed files)
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Incrementally refresh the graph for changed files only",
	Long: `Detects files changed since the last build (by hash) and re-parses only
those files. Significantly faster than a full build for small changesets.

Falls back to a full build if no graph exists yet.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Fallback: if DB is empty, run full build
		paths, err := store.GetIndexedPaths()
		if err != nil || len(paths) == 0 {
			fmt.Println("No existing graph found. Running full build...")
			return runBuildEngine(cmd.Context(), true)
		}

		logger.Log.Info().Msg("starting incremental update")
		return runBuildEngine(cmd.Context(), false)
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
	rootCmd.AddCommand(updateCmd)
}