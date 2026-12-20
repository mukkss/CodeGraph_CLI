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

func TestFlowCompleteness(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping flow completeness test in short mode")
	}

	configsDir := "configs"
	reposDir := "test_repos"
	resultsDir := "results"

	configs, _ := evalutil.LoadAllConfigs(configsDir)
	
	var results [][]string
	headers := []string{"Repo", "Files", "Symbols", "Edges", "Connectivity (Edges/Symbol)"}

	for _, config := range configs {
		t.Run(config.Name, func(t *testing.T) {
			repoPath, _ := evalutil.PrepareRepo(reposDir, config.Name, config.Url, config.Commit)
			_, restore, err := evalutil.SetupStore(repoPath)
			if err != nil {
				t.Fatalf("failed to setup store: %v", err)
			}
			defer restore()

			engine := parser.NewEngine()
			adapters.RegisterAll(engine)
			files, _ := scanner.Scan(".")
			ctx := stdctx.Background()
			for _, file := range files {
				content, _ := os.ReadFile(file.Path)
				relPath := file.Path
				store.UpsertFile(relPath, file.Language, "hash")
				symbols, calls, _ := engine.Parse(ctx, file.Language, relPath, content)
				store.SaveFileResults(relPath, file.Language, "hash", symbols, calls)
			}

			// Post-build: resolve bare edges
			fmt.Println("Before ResolveBareEdges"); store.ResolveBareEdges(); fmt.Println("After ResolveBareEdges")

			// Collect Stats
			fileCount, symbolCount, edgeCount, _ := store.GetGraphStats()
			
			connectivity := 0.0
			if symbolCount > 0 {
				connectivity = float64(edgeCount) / float64(symbolCount)
			}

			results = append(results, evalutil.ResultRow(
				config.Name,
				fileCount,
				symbolCount,
				edgeCount,
				evalutil.Round(connectivity, 3),
			))
		})
	}

	// Generate Report
	report := "# Flow Completeness Evaluation\n\n"
	report += "Measures the density of the call graph (connectivity).\n\n"
	report += evalutil.MarkdownTable(headers, results)
	
	reportPath := filepath.Join(resultsDir, "flow.md")
	os.MkdirAll(resultsDir, 0755)
	os.WriteFile(reportPath, []byte(report), 0644)
	fmt.Printf("\nFlow report written to %s\n", reportPath)
}
