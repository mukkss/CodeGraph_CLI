package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/embeddings"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

var embedCmd = &cobra.Command{
	Use:   "embed",
	Short: "Generate semantic embeddings for the code graph",
	Long: `Generates vector embeddings for all symbols in the graph using the
configured provider (default: Ollama with nomic-embed-text).

Only symbols that have changed since the last embed run are re-embedded.
Run 'codegraph build --with-embeddings' to build and embed in one step.

Prerequisites:
  1. ollama serve          (start Ollama)
  2. ollama pull nomic-embed-text`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runEmbedPipeline(cmd.Context())
	},
}

func init() {
	rootCmd.AddCommand(embedCmd)
}

// runEmbedPipeline is shared by both 'embed' and 'build --with-embeddings'.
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
