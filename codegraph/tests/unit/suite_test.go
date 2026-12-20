package unit

import (
	"os"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/cmd"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// CLITestSuite represents a suite of CLI command tests.
type CLITestSuite struct {
	BaseDir string
}

// Setup creates a temporary directory and changes to it.
func (s *CLITestSuite) Setup(t *testing.T) {
	t.Helper()

	// Ensure store is reset between tests so it picks up the new config
	store.Reset()

	tmp, err := os.MkdirTemp("", "codegraph-cli-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	s.BaseDir = tmp

	origWd, _ := os.Getwd()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}

	t.Cleanup(func() {
		os.Chdir(origWd)
		os.RemoveAll(tmp)
	})
}

// Execute runs the codegraph command with the given arguments.
func (s *CLITestSuite) Execute(args ...string) error {
	root := cmd.GetRootCmd()
	root.SetArgs(args)
	return root.Execute()
}

// InitRepo initializes a CodeGraph repo in the current temp dir.
func (s *CLITestSuite) InitRepo(t *testing.T) {
	t.Helper()
	if err := s.Execute("init"); err != nil {
		t.Fatalf("setup: init failed: %v", err)
	}
}
