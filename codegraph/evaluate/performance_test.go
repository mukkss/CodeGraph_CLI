package evaluate

import (
	stdctx "context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/scanner"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/mukkss/CodeGraph_CLI/codegraph/evaluate/evalutil"
)

func TestPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance test in short mode")
	}

	configsDir := "configs"
	reposDir := "test_repos"
	resultsDir := "results"

	configs, err := evalutil.LoadAllConfigs(configsDir)
	if err != nil {
		t.Fatalf("failed to load configs: %v", err)
	}

	var results [][]string
	headers := []string{"Repo", "Files", "Nodes", "Edges", "Build (s)", "Nodes/s", "DB Size (MB)"}

	for _, config := range configs {
		t.Run(config.Name, func(t *testing.T) {
			// 1. Prepare Repo
			repoPath, err := evalutil.PrepareRepo(reposDir, config.Name, config.Url, config.Commit)
			if err != nil {
				t.Fatalf("failed to prepare repo %s: %v", config.Name, err)
			}

			// 2. Setup Store
			_, restore, err := evalutil.SetupStore(repoPath)
			if err != nil {
				t.Fatalf("failed to setup store for %s: %v", config.Name, err)
			}
			defer restore()

			// 3. Build Graph (Timed)
			engine := parser.NewEngine()
			adapters.RegisterAll(engine)

			start := time.Now()
			
			// Simple full build logic
			files, err := scanner.Scan(".")
			if err != nil {
				t.Fatalf("scan failed: %v", err)
			}

			ctx := stdctx.Background()
			for _, file := range files {
				content, _ := os.ReadFile(file.Path)
				relPath := file.Path
				
				if err := store.UpsertFile(relPath, file.Language, "hash"); err != nil {
					t.Fatalf("failed to upsert file %s: %v", relPath, err)
				}

				symbols, calls, _ := engine.Parse(ctx, file.Language, relPath, content)
				if err := store.SaveFileResults(relPath, file.Language, "hash", symbols, calls); err != nil {
					t.Fatalf("failed to save file results for %s: %v", relPath, err)
				}
			}

			duration := time.Since(start).Seconds()

			// 4. Collect Stats
			fileCount, symbolCount, edgeCount, _ := store.GetGraphStats()
			dbPath := ".codegraph/graph.db"
			dbInfo, err := os.Stat(dbPath)
			dbSizeMB := 0.0
			if err == nil {
				dbSizeMB = float64(dbInfo.Size()) / (1024 * 1024)
			}

			nodesPerSec := float64(symbolCount) / duration
			if duration == 0 {
				nodesPerSec = 0
			}

			results = append(results, evalutil.ResultRow(
				config.Name,
				fileCount,
				symbolCount,
				edgeCount,
				evalutil.Round(duration, 2),
				int(nodesPerSec),
				evalutil.Round(dbSizeMB, 2),
			))
		})
	}

	// 5. Generate Report
	report := "# Performance Evaluation\n\n"
	report += evalutil.MarkdownTable(headers, results)
	
	reportPath := filepath.Join(resultsDir, "performance.md")
	os.MkdirAll(resultsDir, 0755)
	os.WriteFile(reportPath, []byte(report), 0644)
	fmt.Printf("\nPerformance report written to %s\n", reportPath)
}
