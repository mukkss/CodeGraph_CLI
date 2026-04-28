package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/embeddings"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Semantic search across the code graph",
	Long: `Finds code by meaning using vector similarity. Unlike callers/impact which
work on exact names, search understands natural language queries.

Examples:
  codegraph search "token refresh logic"
  codegraph search "database connection pooling"
  codegraph search "user authentication flow"

Requires embeddings to be generated first:
  codegraph embed
  # or: codegraph build --with-embeddings`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := strings.Join(args, " ")
		limit, _ := cmd.Flags().GetInt("limit")
		return runSearchCmd(cmd.Context(), query, limit)
	},
}

func init() {
	searchCmd.Flags().IntP("limit", "n", 5, "Number of results to return")
	rootCmd.AddCommand(searchCmd)
}

func runSearchCmd(ctx context.Context, query string, limit int) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Apply defaults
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

	var provider embeddings.Embedder
	switch ecfg.Provider {
	case "ollama":
		provider = embeddings.NewOllamaProvider(ecfg.BaseURL, ecfg.Model)
	default:
		return fmt.Errorf("unknown embedding provider %q", ecfg.Provider)
	}

	// Preflight check before doing any work
	if err := provider.PreflightCheck(ctx); err != nil {
		return err
	}

	// Embed the search query
	queryVec, err := provider.EmbedQuery(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to embed query: %w", err)
	}

	// Search
	results, err := embeddings.Search(queryVec, query, limit)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	if len(results) == 0 {
		fmt.Println("No results found. Have you run 'codegraph embed' yet?")
		return nil
	}

	// Render results
	fmt.Printf("\nTop %d matches for %q:\n\n", len(results), query)
	for i, r := range results {
		// Extract just the symbol name from "file::symbol"
		parts := strings.SplitN(r.QualifiedName, "::", 2)
		symbolName := r.QualifiedName
		if len(parts) == 2 {
			symbolName = parts[1]
		}

		fmt.Printf("  %d. %-50s score: %.2f\n", i+1,
			fmt.Sprintf("%s::%s", r.FilePath, symbolName),
			r.FinalScore,
		)
	}
	fmt.Println()

	return nil
}
