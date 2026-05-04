package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/embeddings"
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
	adapters.RegisterAll(engine)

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


// build — unified indexing command (handles incremental, full, and embeddings)
var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Index the repository and build the code graph",
	Long: `Parses source files and builds the repository graph.
By default, it performs an incremental update (only re-parsing changed files).

Flags:
  --force    Force a full rebuild of the entire graph.
  --embed    Generate semantic embeddings after indexing.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		force, _ := cmd.Flags().GetBool("force")
		embed, _ := cmd.Flags().GetBool("embed")

		// Fallback: if DB is empty, always run full build
		if !force {
			paths, err := store.GetIndexedPaths()
			if err != nil || len(paths) == 0 {
				fmt.Println("No existing graph found. Running full build...")
				force = true
			}
		}

		if force {
			logger.Log.Info().Msg("starting full build")
		} else {
			logger.Log.Info().Msg("starting incremental update")
		}

		if err := runBuildEngine(cmd.Context(), force); err != nil {
			return err
		}

		if embed {
			fmt.Println()
			return runEmbedPipeline(cmd.Context())
		}
		return nil
	},
}

// runEmbedPipeline is the shared logic for generating vector embeddings.
func runEmbedPipeline(ctx context.Context) error {
	start := time.Now()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Apply config defaults for embeddings
	ecfg := cfg.Embeddings
	if ecfg.Provider == "" {
		ecfg.Provider = "ollama"
	}
	if ecfg.Model == "" {
		ecfg.Model = "nomic-embed-text"
	}
	if ecfg.BaseURL == "" {
		ecfg.BaseURL = "http://localhost:11434"
	}
	if ecfg.BatchSize <= 0 {
		ecfg.BatchSize = 20
	}

	// Build provider
	var provider embeddings.Embedder
	switch ecfg.Provider {
	case "ollama":
		provider = embeddings.NewOllamaProvider(ecfg.BaseURL, ecfg.Model)
	default:
		return fmt.Errorf("unknown embedding provider %q — only 'ollama' is supported currently", ecfg.Provider)
	}

	fmt.Printf("Embedding with %s...\n", provider.Name())

	// Preflight: fail fast before touching any data
	if err := provider.PreflightCheck(ctx); err != nil {
		return err
	}

	// 1. Build text representations of all graph nodes
	nodes, err := embeddings.BuildNodeTexts()
	if err != nil {
		return fmt.Errorf("failed to build node texts: %w", err)
	}

	fmt.Printf("Symbols  : %d total\n", len(nodes))

	// 2. Separate into new/changed vs unchanged
	var toEmbed []embeddings.NodeText
	skipped := 0

	currentNames := map[string]bool{}
	for _, n := range nodes {
		currentNames[n.QualifiedName] = true
		existingHash, err := store.GetEmbeddingHash(n.QualifiedName)
		if err != nil {
			return err
		}
		if existingHash == n.ContentHash {
			skipped++
			continue
		}
		toEmbed = append(toEmbed, n)
	}

	// 3. Remove stale embeddings for deleted symbols
	deleted, err := store.DeleteEmbeddingsNotIn(currentNames)
	if err != nil {
		return fmt.Errorf("failed to prune stale embeddings: %w", err)
	}

	fmt.Printf("Skipped  : %d unchanged\n", skipped)

	if len(toEmbed) == 0 {
		fmt.Printf("Embedded : 0 (nothing changed)\n")
		if deleted > 0 {
			fmt.Printf("Deleted  : %d stale\n", deleted)
		}
		fmt.Printf("Elapsed  : %s\n", time.Since(start).Round(time.Millisecond))
		return nil
	}

	// 4. Embed in batches
	embedded := 0
	batchSize := ecfg.BatchSize

	for i := 0; i < len(toEmbed); i += batchSize {
		end := i + batchSize
		if end > len(toEmbed) {
			end = len(toEmbed)
		}
		batch := toEmbed[i:end]

		texts := make([]string, len(batch))
		for j, n := range batch {
			texts[j] = n.Text
		}

		vecs, err := provider.Embed(ctx, texts)
		if err != nil {
			return fmt.Errorf("embedding failed at batch %d: %w", i/batchSize+1, err)
		}

		for j, n := range batch {
			if err := store.SaveEmbedding(
				n.QualifiedName, n.Kind, n.FilePath,
				n.ContentHash, provider.Name(), vecs[j],
			); err != nil {
				return fmt.Errorf("failed to save embedding for %s: %w", n.QualifiedName, err)
			}
			embedded++
		}

		fmt.Printf("\r  Progress: %d / %d", embedded, len(toEmbed))
	}

	fmt.Printf("\rEmbedded : %d updated                     \n", embedded)
	if deleted > 0 {
		fmt.Printf("Deleted  : %d stale\n", deleted)
	}
	fmt.Printf("Elapsed  : %s\n", time.Since(start).Round(time.Millisecond))
	return nil
}

func init() {
	buildCmd.Flags().Bool("force", false, "Force a full rebuild of the entire graph")
	buildCmd.Flags().Bool("embed", false, "Generate semantic embeddings after indexing (requires Ollama)")
	rootCmd.AddCommand(buildCmd)
}
