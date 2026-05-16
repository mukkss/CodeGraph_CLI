package cmd

import (
	"context"
	"fmt"
	"os"
	"runtime"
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

const (
	largeFileSizeBytes = 2 * 1024 * 1024 // 2 MB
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
		printSummary(len(files), 0, skipped, deleted, 0, 0, time.Since(start))
		return nil
	}

	// 3. Set up parallel parsing pipeline
	// Workers: NumCPU*2 for parsing only (CPU-bound).
	// Results channel is bounded to 1000 to prevent memory explosion
	// if parsing outpaces DB writes (backpressure).
	numWorkers := runtime.NumCPU() * 2
	if numWorkers < 2 {
		numWorkers = 2
	}

	type result struct {
		file    models.FileRecord
		symbols []parser.Symbol
		calls   []parser.Call
		err     error
	}

	jobs    := make(chan models.FileRecord, numWorkers*2)
	results := make(chan result, 1000) // bounded — workers block when full

	engine := parser.NewEngine()
	adapters.RegisterAll(engine)

	// Start workers — parse only, no DB access.
	for w := 0; w < numWorkers; w++ {
		go func() {
			for f := range jobs {
				info, statErr := os.Stat(f.Path)
				if statErr != nil {
					results <- result{file: f, err: statErr}
					continue
				}

				content, readErr := os.ReadFile(f.Path)
				if readErr != nil {
					results <- result{file: f, err: readErr}
					continue
				}

				var parseCtx context.Context
				var cancel context.CancelFunc
				if info.Size() > largeFileSizeBytes {
					// Large file: top-level-only parse with a short deadline.
					logger.Log.Info().
						Str("path", f.Path).
						Int64("size_bytes", info.Size()).
						Msg("large file — top-level parse only")
					parseCtx, cancel = context.WithTimeout(ctx, 5*time.Second)
				} else {
					parseCtx, cancel = context.WithTimeout(ctx, 10*time.Second)
				}

				syms, calls, parseErr := engine.Parse(parseCtx, f.Language, f.Path, content)
				cancel()

				results <- result{f, syms, calls, parseErr}
			}
		}()
	}

	// Push jobs
	for _, f := range toProcess {
		jobs <- f
	}
	close(jobs)

	// 4. Single DB writer — drains results channel sequentially (SQLite safety).
	updated        := 0
	symbolsUpdated := 0
	for i := 0; i < len(toProcess); i++ {
		res := <-results
		if res.err != nil {
			logger.Log.Warn().Str("path", res.file.Path).Err(res.err).Msg("failed to process file")
			continue
		}

		if err := store.SaveFileResults(res.file.Path, res.file.Language, res.file.Hash, res.symbols, res.calls); err != nil {
			logger.Log.Error().Str("path", res.file.Path).Err(err).Msg("failed to save results")
			continue
		}

		updated++
		symbolsUpdated += len(res.symbols)
	}

	// 5. Post-build: resolve bare edges for cross-file graph correctness
	resolved, resolveErr := store.ResolveBareEdges()
	if resolveErr != nil {
		logger.Log.Warn().Err(resolveErr).Msg("edge resolution encountered errors")
	}
	if resolved > 0 {
		fmt.Printf("Resolved : %d cross-file edges\n", resolved)
	}

	elapsed := time.Since(start)
	nodesPerSec := 0
	if secs := elapsed.Seconds(); secs > 0 {
		nodesPerSec = int(float64(symbolsUpdated) / secs)
	}

	printSummary(len(files), updated, skipped, deleted, symbolsUpdated, nodesPerSec, elapsed)
	return nil
}

func printSummary(total, updated, skipped, deleted, symbols, nodesPerSec int, elapsed time.Duration) {
	fmt.Printf("Scanned  : %d files\n", total)
	fmt.Printf("Updated  : %d  |  Skipped: %d  |  Deleted: %d\n", updated, skipped, deleted)
	fmt.Printf("Symbols  : %d updated  (%d nodes/sec)\n", symbols, nodesPerSec)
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
