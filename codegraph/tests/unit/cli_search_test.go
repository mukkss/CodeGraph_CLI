package unit

import (
	"os"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

func TestCLI_Search(t *testing.T) {
	testutil.RequireOllama(t)

	s := &CLITestSuite{}
	s.Setup(t)
	s.InitRepo(t)

	// 1. Setup a file with a known symbol
	content := []byte("package main\nfunc MySpecialFunction() {}\n")
	if err := os.WriteFile("test.go", content, 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Build the graph
	if err := s.Execute("build", "--log-level", "error"); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	// 3. Run 'search'
	if err := s.Execute("search", "MySpecialFunction"); err != nil {
		t.Fatalf("search failed: %v", err)
	}

}
