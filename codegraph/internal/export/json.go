package export

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// confidenceScores maps confidence levels to numeric scores.
var confidenceScores = map[string]float64{
	"EXTRACTED": 1.0,
	"INFERRED":  0.5,
	"AMBIGUOUS": 0.2,
}

// jsonNode is the wire format for a node in the JSON export.
type jsonNode struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Kind      string `json:"kind"`
	FilePath  string `json:"file_path"`
	Community int    `json:"community"`
	Degree    int    `json:"degree"`
}

// jsonLink is the wire format for an edge in the JSON export.
type jsonLink struct {
	Source          string  `json:"source"`
	Target          string  `json:"target"`
	Relation        string  `json:"relation"`
	Confidence      string  `json:"confidence"`
	ConfidenceScore float64 `json:"confidence_score"`
}

// jsonGraph is the top-level JSON structure (node-link format).
type jsonGraph struct {
	Nodes []jsonNode `json:"nodes"`
	Links []jsonLink `json:"links"`
}

// WriteJSON exports the graph as a node-link JSON file.
//
// Safety: if outputPath already exists and the new graph has fewer nodes,
// the write is refused unless force=true (mirrors Python shrink-guard).
func WriteJSON(nodes []VisNode, edges []VisEdge, outputPath string, force bool) error {
	// Shrink guard
	if !force {
		if data, err := os.ReadFile(outputPath); err == nil {
			var existing jsonGraph
			if json.Unmarshal(data, &existing) == nil {
				if len(nodes) < len(existing.Nodes) {
					return fmt.Errorf(
						"new graph has %d nodes but %s already has %d — refusing to overwrite (use --force to override)",
						len(nodes), outputPath, len(existing.Nodes),
					)
				}
			}
		}
	}

	jNodes := make([]jsonNode, len(nodes))
	for i, n := range nodes {
		jNodes[i] = jsonNode{
			ID:        n.ID,
			Label:     n.Label,
			Kind:      n.Kind,
			FilePath:  n.FilePath,
			Community: n.Community,
			Degree:    n.Degree,
		}
	}

	jLinks := make([]jsonLink, len(edges))
	for i, e := range edges {
		score := confidenceScores[e.Confidence]
		if score == 0 {
			score = 1.0
		}
		jLinks[i] = jsonLink{
			Source:          e.From,
			Target:          e.To,
			Relation:        e.Relation,
			Confidence:      e.Confidence,
			ConfidenceScore: score,
		}
	}

	graph := jsonGraph{Nodes: jNodes, Links: jLinks}
	
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(graph); err != nil {
		return fmt.Errorf("json marshal failed: %w", err)
	}

	// XSS safety: replace </  with <\/ so the JSON is safe to embed in HTML <script> tags
	safe := strings.ReplaceAll(b.String(), "</", `<\/`)

	return os.WriteFile(outputPath, []byte(safe), 0644)
}
