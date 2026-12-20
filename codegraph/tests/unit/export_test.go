package unit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/export"
)

func TestWriteJSON(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "graph.json")

	nodes := []export.VisNode{
		{ID: "n1", Label: "node1", Kind: "function", FilePath: "a.go", Community: 0, Degree: 1},
		{ID: "n2", Label: "node2", Kind: "function", FilePath: "b.go", Community: 0, Degree: 1},
	}
	edges := []export.VisEdge{
		{From: "n1", To: "n2", Relation: "CALLS", Confidence: "EXTRACTED"},
	}

	// 1. Initial write
	err := export.WriteJSON(nodes, edges, outPath, false)
	if err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	// Verify content
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Nodes []interface{} `json:"nodes"`
		Links []interface{} `json:"links"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal exported JSON: %v", err)
	}
	if len(decoded.Nodes) != 2 || len(decoded.Links) != 1 {
		t.Errorf("expected 2 nodes and 1 link, got %d and %d", len(decoded.Nodes), len(decoded.Links))
	}

	// 2. Shrink guard test (write fewer nodes)
	smallNodes := []export.VisNode{{ID: "n1"}}
	err = export.WriteJSON(smallNodes, nil, outPath, false)
	if err == nil {
		t.Error("expected error due to shrink guard, but got nil")
	}
	if !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Errorf("expected 'refusing to overwrite' error, got: %v", err)
	}

	// 3. Force overwrite
	err = export.WriteJSON(smallNodes, nil, outPath, true)
	if err != nil {
		t.Errorf("expected success with force=true, got error: %v", err)
	}
}

func TestWriteHTML_XSSSafety(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "graph.html")

	// Malicious label containing a script tag closer
	nodes := []export.VisNode{
		{ID: "n1", Label: "</script><script>alert(1)</script>", Kind: "function"},
	}
	
	err := export.WriteHTML(nodes, nil, nil, nil, outPath)
	if err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	// Check for the XSS safety replacement: </ -> <\/
	// Note: html/template.JS might be doing its own JSON-safe escaping 
	// which might be different from our manual <\/ replacement.
	
	// We expect the one in the nodes data to be escaped.
	if strings.Contains(string(content), `<\/script>`) {
		t.Log("XSS safety escaping found")
	} else {
		t.Errorf("failed to find escaped script tags in HTML output. Content contains </script>: %v", strings.Contains(string(content), "</script>"))
	}
}
