package unit

import (
	"os"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/deadcode"
)

// TestCLI_DeadCode_Integration indexes a small Go repo and checks the
// dead-code report end to end (build -> store -> analysis -> command).
func TestCLI_DeadCode_Integration(t *testing.T) {
	s := &CLITestSuite{}
	s.Setup(t)
	s.InitRepo(t)

	src := `package main

func main() {
	used()
}

func used() {}

func orphan() {}

func Exposed() {}
`
	if err := os.WriteFile("main.go", []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	if err := s.Execute("build", "--log-level", "error"); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	report, err := deadcode.Find(deadcode.Options{})
	if err != nil {
		t.Fatalf("deadcode.Find failed: %v", err)
	}
	names := findingNames(report)

	if !names["orphan"] {
		t.Errorf("expected orphan to be reported, got %v", names)
	}
	if names["used"] {
		t.Errorf("used is called from main and must not be reported")
	}
	if names["main"] {
		t.Errorf("main is an entry point and must not be reported")
	}
	if names["Exposed"] {
		t.Errorf("exported symbols must be excluded by default")
	}

	full, err := deadcode.Find(deadcode.Options{IncludeExported: true})
	if err != nil {
		t.Fatalf("deadcode.Find (exported) failed: %v", err)
	}
	if !findingNames(full)["Exposed"] {
		t.Errorf("Exposed must be reported with IncludeExported")
	}

	if err := s.Execute("deadcode"); err != nil {
		t.Errorf("deadcode command failed: %v", err)
	}
	if err := s.Execute("deadcode", "--json", "--include-exported"); err != nil {
		t.Errorf("deadcode --json failed: %v", err)
	}
}
