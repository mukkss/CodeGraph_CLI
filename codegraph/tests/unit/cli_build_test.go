package unit

import (
	"os"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/tests/testutil"
)

func TestCLI_Build(t *testing.T) {
	s := &CLITestSuite{}
	s.Setup(t)
	s.InitRepo(t)

	// 1. Create a dummy Go file from fixture
	goFixture := testutil.GetFixturePath(t, "sample_go.go")
	content, err := os.ReadFile(goFixture)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("main.go", content, 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Run 'build'
	// We use --log-level error to keep output clean
	if err := s.Execute("build", "--log-level", "error"); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	// 3. Verify that the database now has symbols
	// We can't easily check the DB from here without knowing the path, 
	// but we can check if it exists in .codegraph/graph.db
	if _, err := os.Stat(".codegraph/graph.db"); os.IsNotExist(err) {
		t.Error("graph.db was not created after build")
	}
}
