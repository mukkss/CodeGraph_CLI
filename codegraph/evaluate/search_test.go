package evaluate

import (
	stdctx "context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/scanner"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/evaluate/evalutil"
)

func TestSearchQuality(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping search quality test in short mode")
	}

	configsDir := "configs"
	reposDir := "test_repos"
	resultsDir := "results"

	configs, err := evalutil.LoadAllConfigs(configsDir)
	if err != nil {
		t.Fatalf("failed to load configs: %v", err)
	}

	var results [][]string
	headers := []string{"Repo", "Query", "Expected", "Found At", "Reciprocal Rank"}

	for _, config := range configs {
		t.Run(config.Name, func(t *testing.T) {
			// 1. Prepare Repo & Build
			repoPath, _ := evalutil.PrepareRepo(reposDir, config.Name, config.Url, config.Commit)
			_, restore, err := evalutil.SetupStore(repoPath)
			if err != nil {
				t.Fatalf("failed to setup store for %s: %v", config.Name, err)
			}
			defer restore()

			engine := parser.NewEngine()
			adapters.RegisterAll(engine)
			files, _ := scanner.Scan(".")
			ctx := stdctx.Background()
			for _, file := range files {
				content, _ := os.ReadFile(file.Path)
				relPath := file.Path

				if err := store.UpsertFile(relPath, file.Language, "hash"); err != nil {
					t.Fatalf("failed to upsert file %s: %v", relPath, err)
				}

				symbols, calls, _ := engine.Parse(ctx, file.Language, relPath, content)
				store.SaveFileResults(relPath, file.Language, "hash", symbols, calls)
			}

			// Post-build: resolve bare edges
			store.ResolveBareEdges()

			// 2. Run Search Queries
			for _, sq := range config.SearchQueries {
				searchResults, _ := store.SearchSymbols(sq.Query, 10)
				
				// Convert results to ID strings for comparison
				var foundIDs []string
				foundAt := -1
				for i, res := range searchResults {
					id := fmt.Sprintf("%s::%s", res.Path, res.Name)
					foundIDs = append(foundIDs, id)
					if id == sq.Expected {
						foundAt = i + 1
					}
				}

				mrr := evalutil.ComputeMRR(sq.Expected, foundIDs)

				foundAtStr := "-"
				if foundAt > 0 {
					foundAtStr = fmt.Sprintf("%d", foundAt)
				}

				results = append(results, evalutil.ResultRow(
					config.Name,
					sq.Query,
					sq.Expected,
					foundAtStr,
					evalutil.Round(mrr, 3),
				))
			}
		})
	}

	// 3. Generate Report
	report := "# Search Quality Evaluation (MRR)\n\n"
	report += evalutil.MarkdownTable(headers, results)
	
	reportPath := filepath.Join(resultsDir, "search.md")
	os.MkdirAll(resultsDir, 0755)
	os.WriteFile(reportPath, []byte(report), 0644)
	fmt.Printf("\nSearch report written to %s\n", reportPath)
}
