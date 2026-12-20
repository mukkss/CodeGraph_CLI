package unit

import (
	"os"
	"testing"
)

func TestCLI_Export(t *testing.T) {
	s := &CLITestSuite{}
	s.Setup(t)
	s.InitRepo(t)

	// 1. Setup a file with a known symbol so build doesn't fail
	content := []byte("package main\nfunc ExportFunc() {}\n")
	if err := os.WriteFile("export.go", content, 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Build the graph
	if err := s.Execute("build", "--log-level", "error"); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	// 2. Export as JSON
	if err := s.Execute("export", "--format", "json", "--output", "graph.json"); err != nil {
		t.Fatalf("export json failed: %v", err)
	}
	if _, err := os.Stat("graph.json"); os.IsNotExist(err) {
		t.Error("graph.json was not created")
	}

	// 3. Export as HTML
	if err := s.Execute("export", "--format", "html", "--output", "graph.html"); err != nil {
		t.Fatalf("export html failed: %v", err)
	}
	if _, err := os.Stat("graph.html"); os.IsNotExist(err) {
		t.Error("graph.html was not created")
	}

	// 4. Export as SVG
	if err := s.Execute("export", "--format", "svg", "--output", "graph.svg"); err != nil {
		t.Fatalf("export svg failed: %v", err)
	}
	if _, err := os.Stat("graph.svg"); os.IsNotExist(err) {
		t.Error("graph.svg was not created")
	}
}
