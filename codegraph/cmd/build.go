package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/logger"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/models"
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

	// 1. Filter files that need processing
	var toProcess []models.FileRecord
	skipped := 0
	for _, f := range files {
		oldHash, err := store.GetFileHash(f.Path)
		if err != nil {
			return err
		}
		if !forceAll && oldHash == f.Hash {
			skipped++
			continue
		}
		toProcess = append(toProcess, f)
	}

	// 2. Delete stale files
	indexed, err := store.GetIndexedPaths()
	if err != nil {
		return err
	}
	current := map[string]bool{}
	for _, f := range files {
		current[f.Path] = true
	}
	deleted := 0
	for _, path := range indexed {
		if !current[path] {
			if err := store.DeleteFile(path); err != nil {
				return err
			}
			deleted++
		}
	}

	if len(toProcess) == 0 {
		printSummary(len(files), 0, skipped, deleted, 0, time.Since(start))
		return nil
	}

	// 3. Set up parallel parsing
	numWorkers := 4 // Hardcoded for now, could be runtime.NumCPU()
	type result struct {
		file    models.FileRecord
		symbols []parser.Symbol
		calls   []parser.Call
		err     error
	}

	jobs := make(chan models.FileRecord, len(toProcess))
	results := make(chan result, len(toProcess))

	// Start workers
	engine := parser.NewEngine()
	engine.RegisterAdapter("go", &adapters.GoAdapter{})
	engine.RegisterAdapter("python", &adapters.PythonAdapter{})
	engine.RegisterAdapter("typescript", &adapters.TypeScriptAdapter{})
	engine.RegisterAdapter("javascript", &adapters.TypeScriptAdapter{})

	for w := 0; w < numWorkers; w++ {
		go func() {
			for f := range jobs {
				content, err := os.ReadFile(f.Path)
				if err != nil {
					results <- result{file: f, err: err}
					continue
				}
				symbols, calls, err := engine.Parse(ctx, f.Language, f.Path, content)
				results <- result{f, symbols, calls, err}
			}
		}()
	}

	// Push jobs
	for _, f := range toProcess {
		jobs <- f
	}
	close(jobs)

	// 4. Collect and save results sequentially (SQLite safety)
	updated := 0
	symbolsUpdated := 0
	for i := 0; i < len(toProcess); i++ {
		res := <-results
		if res.err != nil {
			logger.Log.Warn().Str("path", res.file.Path).Err(res.err).Msg("failed to process file")
			continue
		}

		err := store.SaveFileResults(res.file.Path, res.file.Language, res.file.Hash, res.symbols, res.calls)
		if err != nil {
			logger.Log.Error().Str("path", res.file.Path).Err(err).Msg("failed to save results")
			continue
		}

		updated++
		symbolsUpdated += len(res.symbols)
	}

	printSummary(len(files), updated, skipped, deleted, symbolsUpdated, time.Since(start))
	return nil
}

func printSummary(total, updated, skipped, deleted, symbols int, elapsed time.Duration) {
	fmt.Printf("Scanned  : %d files\n", total)
	fmt.Printf("Updated  : %d  |  Skipped: %d  |  Deleted: %d\n", updated, skipped, deleted)
	fmt.Printf("Symbols  : %d updated\n", symbols)
	fmt.Printf("Elapsed  : %s\n", elapsed.Round(time.Millisecond))
}


// build — full rebuild (forces all files regardless of hash)
var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Full rebuild of the repository graph",
	Long: `Parses all source files and rebuilds the complete code graph from scratch.
Use 'update' for faster incremental refreshes after small changes.

Add --with-embeddings to also generate semantic vectors in one step:
  codegraph build --with-embeddings`,
	RunE: func(cmd *cobra.Command, args []string) error {
		logger.Log.Info().Msg("starting full build")
		if err := runBuildEngine(cmd.Context(), true); err != nil {
			return err
		}

		withEmbeddings, _ := cmd.Flags().GetBool("with-embeddings")
		if withEmbeddings {
			fmt.Println()
			return runEmbedPipeline(cmd.Context())
		}
		return nil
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
	buildCmd.Flags().Bool("with-embeddings", false, "Also generate semantic embeddings after building the graph (requires Ollama)")
	rootCmd.AddCommand(buildCmd)
	rootCmd.AddCommand(updateCmd)
}