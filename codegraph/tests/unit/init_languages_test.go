package unit

import (
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/scanner"
)

func TestInit_DefaultConfigLanguagesEmpty(t *testing.T) {
	s := &CLITestSuite{}
	s.Setup(t)

	if err := s.Execute("init"); err != nil {
		t.Fatalf("init failed: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if len(cfg.Languages) != 0 {
		t.Errorf("default languages should be empty (all languages), got %v", cfg.Languages)
	}
}

func TestInit_DefaultConfigIndexesRust(t *testing.T) {
	s := &CLITestSuite{}
	s.Setup(t)

	if err := s.Execute("init"); err != nil {
		t.Fatalf("init failed: %v", err)
	}
	writeFile(t, s.BaseDir, "lib.rs", "fn main() {}")

	files, err := scanner.Scan(s.BaseDir)
	if err != nil {
		t.Fatal(err)
	}
	got := scannedRel(t, s.BaseDir, files)
	if len(got) != 1 || got[0] != "lib.rs => rust" {
		t.Errorf("expected lib.rs indexed as rust under default config, got %v", got)
	}
}
