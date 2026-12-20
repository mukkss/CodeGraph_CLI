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

func TestWorkflowTokens(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping workflow test in short mode")
	}

	configsDir := "configs"
	reposDir := "test_repos"
	resultsDir := "results"

	configs, _ := evalutil.LoadAllConfigs(configsDir)
	
	var results [][]string
	headers := []string{"Repo", "Workflow", "Task", "Tokens", "Files Found"}

	workflows := []struct {
		Name string
		Task string
	}{
		{"Review", "review the latest changes and explain impact"},
		{"Onboard", "explain the core architecture and entry points"},
		{"Debug", "fix the login authentication bug"},
		{"Architecture", "map out all service dependencies"},
	}

	for _, config := range configs {
		t.Run(config.Name, func(t *testing.T) {
			repoPath, _ := evalutil.PrepareRepo(reposDir, config.Name, config.Url, config.Commit)
			_, restore, err := evalutil.SetupStore(repoPath)
			if err != nil {
				t.Fatalf("failed to setup store for %s: %v", config.Name, err)
			}
			defer restore()

			engine := parser.NewEngine()
			adapters.RegisterAll(engine)
			files, _ := scanner.Scan(".")
			for _, file := range files {
				content, _ := os.ReadFile(file.Path)
				relPath := file.Path

				if err := store.UpsertFile(relPath, file.Language, "hash"); err != nil {
					t.Fatalf("failed to upsert file %s: %v", relPath, err)
				}

				symbols, calls, _ := engine.Parse(stdctx.Background(), file.Language, relPath, content)
				store.SaveFileResults(relPath, file.Language, "hash", symbols, calls)
			}

			// Post-build: resolve bare edges
			store.ResolveBareEdges()

			for _, wf := range workflows {
				ctxResult, err := context.Generate(wf.Task, "auto")
				if err != nil {
					t.Errorf("failed to generate context for %s: %v", wf.Name, err)
					continue
				}

				tokens := evalutil.EstimateTokens(ctxResult.Summary)
				results = append(results, evalutil.ResultRow(
					config.Name,
					wf.Name,
					wf.Task,
					tokens,
					len(ctxResult.RelevantFiles),
				))
			}
		})
	}

	// Generate Report
	report := "# Agent Workflow Simulation Tokens\n\n"
	report += evalutil.MarkdownTable(headers, results)
	
	reportPath := filepath.Join(resultsDir, "workflows.md")
	os.MkdirAll(resultsDir, 0755)
	os.WriteFile(reportPath, []byte(report), 0644)
	fmt.Printf("\nWorkflow report written to %s\n", reportPath)
}
