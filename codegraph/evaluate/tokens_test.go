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
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/context"
	"github.com/mukkss/CodeGraph_CLI/codegraph/evaluate/evalutil"
)

// TestTokenEfficiency measures how much context CodeGraph saves vs an agent
// reading the relevant source files directly.
//
// Correct comparison:
//   rawTokens  = sum of raw content of ALL files context.Generate() deems relevant
//   graphTokens = tokens in ctxResult.Summary (the compressed context)
//
// This answers: "We would have sent X raw tokens; CodeGraph compressed to Y tokens."
func TestTokenEfficiency(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping token efficiency test in short mode")
	}

	configsDir := "configs"
	reposDir := "test_repos"
	resultsDir := "results"

	configs, _ := evalutil.LoadAllConfigs(configsDir)

	var results [][]string
	headers := []string{"Repo", "Task", "Raw Tokens (all relevant files)", "Graph Tokens (summary)", "Reduction %"}

	for _, config := range configs {
		t.Run(config.Name, func(t *testing.T) {
			repoPath, _ := evalutil.PrepareRepo(reposDir, config.Name, config.Url, config.Commit)
			_, restore, err := evalutil.SetupStore(repoPath)
			if err != nil {
				t.Fatalf("failed to setup store: %v", err)
			}
			defer restore()

			// --- Phase 1: Index ALL files first ---
			engine := parser.NewEngine()
			adapters.RegisterAll(engine)
			files, err := scanner.Scan(".")
			if err != nil {
				t.Fatalf("failed to scan repo: %v", err)
			}
			ctx := stdctx.Background()

			for _, file := range files {
				content, _ := os.ReadFile(file.Path)
				relPath := file.Path
				symbols, calls, _ := engine.Parse(ctx, file.Language, relPath, content)
				store.SaveFileResults(relPath, file.Language, "hash", symbols, calls)
			}

			// Post-build: resolve bare edges
			store.ResolveBareEdges()

			// --- Phase 2: Measure token efficiency for representative tasks ---
			// Use entry points and search queries from the config as natural tasks.
			tasks := []string{}
			for _, ep := range config.EntryPoints {
				tasks = append(tasks, fmt.Sprintf("explain %s", ep))
			}
			for _, sq := range config.SearchQueries {
				tasks = append(tasks, sq.Query)
			}

			for _, task := range tasks {
				ctxResult, err := context.Generate(task, "auto")
				if err != nil || len(ctxResult.RelevantFiles) == 0 {
					continue
				}

				// Raw tokens = sum of raw content of EVERY relevant file the
				// agent would have to read without CodeGraph.
				rawTokens := 0
				for _, f := range ctxResult.RelevantFiles {
					raw, readErr := os.ReadFile(f.Path)
					if readErr == nil {
						rawTokens += evalutil.EstimateTokens(string(raw))
					}
				}

				// Graph tokens = the compressed summary CodeGraph produces.
				graphTokens := evalutil.EstimateTokens(ctxResult.Summary)

				if rawTokens == 0 {
					continue
				}

				reduction := evalutil.TokenEfficiency(rawTokens, graphTokens)
				results = append(results, evalutil.ResultRow(
					config.Name,
					task,
					rawTokens,
					graphTokens,
					fmt.Sprintf("%.2f%%", reduction),
				))
			}
		})
	}

	// Generate Report
	report := "# Token Efficiency Evaluation\n\n"
	report += "Comparison: raw tokens across all relevant files vs CodeGraph compressed summary.\n"
	report += "A positive reduction means CodeGraph sent fewer tokens than reading files directly.\n\n"
	report += evalutil.MarkdownTable(headers, results)

	reportPath := filepath.Join(resultsDir, "tokens.md")
	os.MkdirAll(resultsDir, 0755)
	os.WriteFile(reportPath, []byte(report), 0644)
	fmt.Printf("\nToken efficiency report written to %s\n", reportPath)
}
