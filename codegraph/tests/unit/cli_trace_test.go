package unit

import (
	"os"
	"testing"
)

func TestCLI_Trace(t *testing.T) {
	s := &CLITestSuite{}
	s.Setup(t)
	s.InitRepo(t)

	// 1. Setup a caller and a callee
	// Function A calls Function B
	content := []byte(`package main
func B() {}
func A() {
	B()
}
`)
	if err := os.WriteFile("main.go", content, 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Build the graph
	if err := s.Execute("build", "--log-level", "error"); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	// 3. Trace Upstream (Callers)
	// Who calls B? -> A
	if err := s.Execute("trace", "B"); err != nil {
		t.Fatalf("trace upstream failed: %v", err)
	}

	// 4. Trace Downstream (Callees)
	// Who does A call? -> B
	if err := s.Execute("trace", "A", "--downstream"); err != nil {
		t.Fatalf("trace downstream failed: %v", err)
	}

	// 5. Trace with JSON
	if err := s.Execute("trace", "A", "--downstream", "--json"); err != nil {
		t.Fatalf("trace json failed: %v", err)
	}
}
