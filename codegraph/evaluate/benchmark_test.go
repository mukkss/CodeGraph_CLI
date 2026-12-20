package evaluate

import (
	stdctx "context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/evaluate/evalutil"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/adapters"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/scanner"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

func TestBenchmarkGraph(t *testing.T) {
	startTotal := time.Now()
	
	repoPath, err := evalutil.PrepareRepo("test_repos", "fastapi", "https://github.com/tiangolo/fastapi.git", "HEAD")
	if err != nil {
		t.Fatalf("failed to prepare repo: %v", err)
	}

	_, restore, err := evalutil.SetupStore(repoPath)
	if err != nil {
		t.Fatalf("failed to setup store: %v", err)
	}
	defer restore()

	files, err := scanner.Scan(".")
	if err != nil {
		t.Fatalf("failed to scan repo: %v", err)
	}

	engine := parser.NewEngine()
	adapters.RegisterAll(engine)
	ctx := stdctx.Background()

	startParse := time.Now()
	for _, file := range files {
		content, _ := os.ReadFile(file.Path)
		relPath := file.Path
		symbols, calls, _ := engine.Parse(ctx, file.Language, relPath, content)
		store.SaveFileResults(relPath, file.Language, "hash", symbols, calls)
	}
	fmt.Printf("Parse & Save: %v\n", time.Since(startParse))

	startResolve := time.Now()
	store.ResolveBareEdges()
	fmt.Printf("Resolve: %v\n", time.Since(startResolve))
	
	fmt.Printf("Total: %v\n", time.Since(startTotal))
}
