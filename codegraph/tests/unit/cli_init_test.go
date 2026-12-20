package unit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI_Init(t *testing.T) {
	s := &CLITestSuite{}
	s.Setup(t)

	// 1. Run 'init'
	if err := s.Execute("init"); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	// 2. Verify .codegraph directory
	if _, err := os.Stat(".codegraph"); os.IsNotExist(err) {
		t.Error(".codegraph directory was not created")
	}

	// 3. Verify .gitignore
	data, err := os.ReadFile(".gitignore")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), ".codegraph/") {
		t.Error(".gitignore does not contain .codegraph/")
	}

	// 4. Verify config.yaml
	if _, err := os.Stat(filepath.Join(".codegraph", "config.yaml")); os.IsNotExist(err) {
		t.Error("config.yaml was not created")
	}

	// 5. Run 'init' again (should skip/not fail)
	if err := s.Execute("init"); err != nil {
		t.Fatalf("second init failed: %v", err)
	}
}
