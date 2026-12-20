package unit

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/mcp"
)

// pathFixture indexes a small chain Entry -> Middle -> Leaf plus an isolated Lonely.
func pathFixture(t *testing.T, s *CLITestSuite) {
	t.Helper()
	s.Setup(t)
	s.InitRepo(t)
	content := []byte(`package main

func Leaf() {}

func Middle() {
	Leaf()
}

func Entry() {
	Middle()
}

func Lonely() {}
`)
	if err := os.WriteFile("main.go", content, 0644); err != nil {
		t.Fatal(err)
	}
	if err := s.Execute("build", "--log-level", "error"); err != nil {
		t.Fatalf("build failed: %v", err)
	}
}

func TestCLI_Path(t *testing.T) {
	s := &CLITestSuite{}
	pathFixture(t, s)

	if err := s.Execute("path", "Entry", "Leaf"); err != nil {
		t.Fatalf("multi-hop path failed: %v", err)
	}
	if err := s.Execute("path", "Entry", "Leaf", "--json"); err != nil {
		t.Fatalf("json path failed: %v", err)
	}
	if err := s.Execute("path", "Entry", "Entry"); err != nil {
		t.Fatalf("same-node path failed: %v", err)
	}
}

func TestCLI_Path_NoPathExitsNonZero(t *testing.T) {
	s := &CLITestSuite{}
	pathFixture(t, s)

	// Edges point downward, so Leaf cannot reach Entry along outgoing edges.
	if err := s.Execute("path", "Leaf", "Entry"); err == nil {
		t.Fatal("expected error when no path exists")
	}
	if err := s.Execute("path", "Entry", "Lonely"); err == nil {
		t.Fatal("expected error for disconnected symbols")
	}
	if err := s.Execute("path", "Leaf", "Entry", "--undirected"); err != nil {
		t.Fatalf("undirected path failed: %v", err)
	}
}

func TestCLI_Path_UnknownSymbol(t *testing.T) {
	s := &CLITestSuite{}
	pathFixture(t, s)

	if err := s.Execute("path", "Entry", "DoesNotExist"); err == nil {
		t.Fatal("expected error for unknown symbol")
	}
}

func TestMCP_FindPath(t *testing.T) {
	s := &CLITestSuite{}
	pathFixture(t, s)

	args, _ := json.Marshal(map[string]interface{}{"from": "Entry", "to": "Leaf"})
	out, err := mcp.CallTool("find_path", args)
	if err != nil {
		t.Fatalf("find_path failed: %v", err)
	}
	if out == "" {
		t.Fatal("find_path returned empty output")
	}

	args, _ = json.Marshal(map[string]interface{}{"from": "Leaf", "to": "Entry"})
	if _, err := mcp.CallTool("find_path", args); err == nil {
		t.Fatal("expected find_path to report an error when no path exists")
	}
}
