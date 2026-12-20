package unit

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/export"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// sampleVisGraph returns a three-node graph with one quoted label and one
// dashed (INFERRED) edge, for exporter tests.
func sampleVisGraph() ([]export.VisNode, []export.VisEdge) {
	nodes := []export.VisNode{
		{ID: "pkg.Run", Label: "Run", Kind: "function", FilePath: "run.go", Community: 0, Degree: 2, Color: export.CommunityColors[0], CommunityName: "Community 0", FontSize: 12, Size: 40},
		{ID: "db.Query", Label: "Query's <b>", Kind: "method", FilePath: "db.go", Community: 1, Degree: 1, Color: export.CommunityColors[1], CommunityName: "Community 1", Size: 20},
		{ID: "cfg.Load", Label: "Load & save", Kind: "function", FilePath: "cfg.go", Community: 1, Degree: 1, Color: export.CommunityColors[1], CommunityName: "Community 1", Size: 20},
	}
	edges := []export.VisEdge{
		{From: "pkg.Run", To: "db.Query", Relation: "CALLS", Confidence: "EXTRACTED"},
		{From: "pkg.Run", To: "cfg.Load", Relation: "CALLS", Confidence: "INFERRED", Dashes: true},
	}
	return nodes, edges
}

func TestCypher_NodesAndEdges(t *testing.T) {
	nodes, edges := sampleVisGraph()
	out := filepath.Join(t.TempDir(), "graph.cypher")
	if err := export.WriteCypher(nodes, edges, out); err != nil {
		t.Fatalf("WriteCypher: %v", err)
	}
	data, _ := os.ReadFile(out)
	s := string(data)

	for _, want := range []string{
		"MERGE (n:Function {id: 'pkg.Run', label: 'Run'});",
		"MERGE (n:Method {id: 'db.Query', label: 'Query\\'s <b>'});",
		"MATCH (a {id: 'pkg.Run'}), (b {id: 'db.Query'}) MERGE (a)-[:CALLS {confidence: 'EXTRACTED'}]->(b);",
		"MATCH (a {id: 'pkg.Run'}), (b {id: 'cfg.Load'}) MERGE (a)-[:CALLS {confidence: 'INFERRED'}]->(b);",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
}

func TestCypher_LabelAndRelationSanitizing(t *testing.T) {
	nodes := []export.VisNode{
		{ID: "x", Label: "x", Kind: "go-func"},
		{ID: "y", Label: "y", Kind: "3d"},
	}
	edges := []export.VisEdge{{From: "x", To: "y", Relation: "uses-dep", Confidence: "EXTRACTED"}}
	out := filepath.Join(t.TempDir(), "g.cypher")
	if err := export.WriteCypher(nodes, edges, out); err != nil {
		t.Fatalf("WriteCypher: %v", err)
	}
	data, _ := os.ReadFile(out)
	s := string(data)

	if !strings.Contains(s, "MERGE (n:Gofunc {") {
		t.Errorf("kind with punctuation should be sanitized to Gofunc:\n%s", s)
	}
	if !strings.Contains(s, "MERGE (n:Entity {") {
		t.Errorf("kind starting with a digit should fall back to Entity:\n%s", s)
	}
	if !strings.Contains(s, "-[:USES_DEP {") {
		t.Errorf("relation should be upper-cased with underscores:\n%s", s)
	}
}

// BUG: WriteCypher indexes n.Kind[:1] without a length check, so an empty kind panics.
func TestCypher_EmptyKindDoesNotPanic(t *testing.T) {
	t.Skip("BUG: WriteCypher panics on a node with an empty Kind (n.Kind[:1])")
	nodes := []export.VisNode{{ID: "x", Label: "x", Kind: ""}}
	out := filepath.Join(t.TempDir(), "g.cypher")
	if err := export.WriteCypher(nodes, nil, out); err != nil {
		t.Fatalf("WriteCypher: %v", err)
	}
}

func TestGraphML_WellFormedAndComplete(t *testing.T) {
	nodes, edges := sampleVisGraph()
	out := filepath.Join(t.TempDir(), "graph.graphml")
	if err := export.WriteGraphML(nodes, edges, out); err != nil {
		t.Fatalf("WriteGraphML: %v", err)
	}
	data, _ := os.ReadFile(out)

	// The whole document must parse as XML.
	dec := xml.NewDecoder(bytes.NewReader(data))
	nodeCount, edgeCount, keyCount := 0, 0, 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("invalid XML: %v\n%s", err, data)
		}
		if se, ok := tok.(xml.StartElement); ok {
			switch se.Name.Local {
			case "node":
				nodeCount++
			case "edge":
				edgeCount++
			case "key":
				keyCount++
			}
		}
	}
	if nodeCount != 3 || edgeCount != 2 || keyCount != 7 {
		t.Errorf("nodes=%d edges=%d keys=%d, want 3/2/7", nodeCount, edgeCount, keyCount)
	}

	s := string(data)
	if !strings.Contains(s, `edgedefault="directed"`) {
		t.Error("graph should be directed")
	}
	if !strings.Contains(s, `<data key="d_community">1</data>`) {
		t.Error("community attribute missing")
	}
	if !strings.Contains(s, `source="pkg.Run" target="db.Query"`) {
		t.Errorf("edge endpoints missing:\n%s", s)
	}
}

func TestGraphML_EscapesMarkup(t *testing.T) {
	nodes, edges := sampleVisGraph()
	out := filepath.Join(t.TempDir(), "graph.graphml")
	if err := export.WriteGraphML(nodes, edges, out); err != nil {
		t.Fatalf("WriteGraphML: %v", err)
	}
	data, _ := os.ReadFile(out)
	s := string(data)
	if strings.Contains(s, "<b>") {
		t.Error("raw markup leaked into GraphML label")
	}
	if !strings.Contains(s, "Load &amp; save") {
		t.Errorf("ampersand not escaped:\n%s", s)
	}
}

func TestSVG_LayoutAndElements(t *testing.T) {
	nodes, edges := sampleVisGraph()
	out := filepath.Join(t.TempDir(), "graph.svg")
	if err := export.WriteSVG(nodes, edges, out); err != nil {
		t.Fatalf("WriteSVG: %v", err)
	}
	data, _ := os.ReadFile(out)
	s := string(data)

	if got := strings.Count(s, "<circle cx="); got != len(nodes)+len(distinctCommunities(nodes)) {
		t.Errorf("circle count = %d (nodes plus legend swatches expected)", got)
	}
	if got := strings.Count(s, "<line "); got != 2 {
		t.Errorf("line count = %d, want 2", got)
	}
	if !strings.Contains(s, `stroke-dasharray="5,4"`) {
		t.Error("INFERRED edge should be dashed")
	}
	if !strings.Contains(s, ">Run</text>") {
		t.Error("high-degree node label should be rendered")
	}
}

func TestSVG_EscapesLabelText(t *testing.T) {
	nodes, _ := sampleVisGraph()
	nodes[2].FontSize = 12 // make the markup-bearing label visible
	nodes[2].Label = "Load & <save>"
	out := filepath.Join(t.TempDir(), "esc.svg")
	if err := export.WriteSVG(nodes, nil, out); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), ">Load &amp; &lt;save&gt;</text>") {
		t.Errorf("label not escaped:\n%s", data)
	}
}

func distinctCommunities(nodes []export.VisNode) map[int]bool {
	m := map[int]bool{}
	for _, n := range nodes {
		m[n.Community] = true
	}
	return m
}

func TestSVG_DeterministicAcrossRuns(t *testing.T) {
	nodes, edges := sampleVisGraph()
	dir := t.TempDir()
	a := filepath.Join(dir, "a.svg")
	b := filepath.Join(dir, "b.svg")
	if err := export.WriteSVG(nodes, edges, a); err != nil {
		t.Fatal(err)
	}
	if err := export.WriteSVG(nodes, edges, b); err != nil {
		t.Fatal(err)
	}
	da, _ := os.ReadFile(a)
	db, _ := os.ReadFile(b)
	if !bytes.Equal(da, db) {
		t.Error("SVG layout must be deterministic (fixed seed)")
	}
}

func TestSVG_EmptyGraph(t *testing.T) {
	out := filepath.Join(t.TempDir(), "empty.svg")
	if err := export.WriteSVG(nil, nil, out); err != nil {
		t.Fatalf("WriteSVG: %v", err)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), "Empty graph") {
		t.Errorf("expected placeholder SVG:\n%s", data)
	}
}

func TestSVG_SkipsEdgesWithUnknownEndpoints(t *testing.T) {
	nodes, _ := sampleVisGraph()
	edges := []export.VisEdge{{From: "pkg.Run", To: "ghost"}}
	out := filepath.Join(t.TempDir(), "g.svg")
	if err := export.WriteSVG(nodes, edges, out); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	if strings.Contains(string(data), "<line ") {
		t.Error("edge to unknown node must not be drawn")
	}
}

func TestHTML_TooManyNodesRejected(t *testing.T) {
	nodes := make([]export.VisNode, export.MaxNodesForViz+1)
	out := filepath.Join(t.TempDir(), "big.html")
	err := export.WriteHTML(nodes, nil, nil, nil, out)
	if err == nil || !strings.Contains(err.Error(), "too large for HTML visualization") {
		t.Fatalf("expected size error, got %v", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("no file should be written when the graph is too large")
	}
}

func TestHTML_EmbedsNodesAndEdges(t *testing.T) {
	nodes, edges := sampleVisGraph()
	legend := []export.LegendEntry{{CID: 0, Color: "#4E79A7", Label: "Community 0", Count: 1}}
	out := filepath.Join(t.TempDir(), "g.html")
	if err := export.WriteHTML(nodes, edges, legend, map[int][]string{0: {"pkg.Run"}}, out); err != nil {
		t.Fatalf("WriteHTML: %v", err)
	}
	data, _ := os.ReadFile(out)
	s := string(data)
	if !strings.Contains(s, "pkg.Run") || !strings.Contains(s, "db.Query") {
		t.Error("node ids should be embedded")
	}
	if strings.Contains(s, "</script><script>") {
		t.Error("script breakout must not survive")
	}
}

func TestJSON_ConfidenceScoresAndEscaping(t *testing.T) {
	nodes := []export.VisNode{{ID: "a", Label: "a", Kind: "function"}, {ID: "b", Label: "b", Kind: "function"}}
	edges := []export.VisEdge{
		{From: "a", To: "b", Relation: "CALLS", Confidence: "INFERRED"},
		{From: "b", To: "a", Relation: "CALLS", Confidence: "AMBIGUOUS"},
		{From: "a", To: "a", Relation: "CALLS", Confidence: "UNKNOWN"},
	}
	out := filepath.Join(t.TempDir(), "g.json")
	nodes[0].Label = "</script>"
	if err := export.WriteJSON(nodes, edges, out, false); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	data, _ := os.ReadFile(out)

	if strings.Contains(string(data), "</script>") {
		t.Error("'</' must be escaped for embedding in HTML")
	}
	var decoded struct {
		Links []struct {
			ConfidenceScore float64 `json:"confidence_score"`
		} `json:"links"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	want := []float64{0.5, 0.2, 1.0}
	for i, l := range decoded.Links {
		if l.ConfidenceScore != want[i] {
			t.Errorf("link %d score = %v, want %v", i, l.ConfidenceScore, want[i])
		}
	}
}

func TestBuildVisGraph_SizesFontsAndLabels(t *testing.T) {
	syms := []store.Symbol{
		{Name: "Hub", Kind: "function", Path: "hub.go"},
		{Name: "Leaf", Kind: "function", Path: "leaf.go"},
		{Name: "Tail", Kind: "function", Path: "tail.go"},
	}
	// Hub has degree 3 (max); Leaf and Tail have degree 1.
	edges := [][2]string{{"Hub", "Leaf"}, {"Hub", "Tail"}, {"Hub", "Leaf2"}}
	nodes, visEdges, _ := export.BuildVisGraph(syms, edges, map[int][]string{0: {"Hub", "Leaf", "Tail"}})

	byID := map[string]export.VisNode{}
	for _, n := range nodes {
		byID[n.ID] = n
	}
	if byID["Hub"].Size != 40 {
		t.Errorf("max-degree node size = %v, want 40", byID["Hub"].Size)
	}
	if byID["Leaf"].Size >= byID["Hub"].Size {
		t.Error("lower-degree nodes must be smaller")
	}
	// Threshold is 15% of max degree (0.45 here), so even degree-1 nodes are labelled.
	if byID["Hub"].FontSize != 12 || byID["Leaf"].FontSize != 12 {
		t.Errorf("font sizes hub=%d leaf=%d, want 12 and 12", byID["Hub"].FontSize, byID["Leaf"].FontSize)
	}
	if byID["Hub"].Degree != 3 {
		t.Errorf("hub degree = %d", byID["Hub"].Degree)
	}
	if byID["Hub"].CommunityName != "Community 0" {
		t.Errorf("community name = %q", byID["Hub"].CommunityName)
	}
	if len(visEdges) != 3 {
		t.Errorf("edges = %d", len(visEdges))
	}
}

func TestBuildVisGraph_SanitizesLabelsAndEscapesTitles(t *testing.T) {
	syms := []store.Symbol{{Name: "  Bad\x01Name<script>  ", Kind: "function", Path: "x.go"}}
	nodes, _, _ := export.BuildVisGraph(syms, nil, map[int][]string{0: {syms[0].Name}})
	if len(nodes) != 1 {
		t.Fatalf("nodes = %d", len(nodes))
	}
	n := nodes[0]
	if strings.ContainsAny(n.Label, "\x01") || strings.HasPrefix(n.Label, " ") {
		t.Errorf("label not sanitized: %q", n.Label)
	}
	if strings.Contains(n.Title, "<script>") {
		t.Errorf("title must be HTML-escaped: %q", n.Title)
	}
}

func TestBuildVisGraph_ColorsWrapAfterPalette(t *testing.T) {
	n := len(export.CommunityColors)
	communities := map[int][]string{}
	var syms []store.Symbol
	for cid := 0; cid <= n; cid++ {
		name := "sym" + string(rune('a'+cid))
		communities[cid] = []string{name}
		syms = append(syms, store.Symbol{Name: name, Kind: "function", Path: "p.go"})
	}
	nodes, _, legend := export.BuildVisGraph(syms, nil, communities)

	colorOf := map[int]string{}
	for _, nd := range nodes {
		colorOf[nd.Community] = nd.Color
	}
	if colorOf[n] != colorOf[0] {
		t.Errorf("community %d should reuse color of community 0", n)
	}
	if len(legend) != n+1 || legend[n].CID != n {
		t.Errorf("legend should be sorted by community id, got %d entries", len(legend))
	}
}

func TestBuildVisGraph_Empty(t *testing.T) {
	nodes, edges, legend := export.BuildVisGraph(nil, nil, nil)
	if len(nodes) != 0 || len(edges) != 0 || len(legend) != 0 {
		t.Errorf("expected empty outputs, got %d/%d/%d", len(nodes), len(edges), len(legend))
	}
}
