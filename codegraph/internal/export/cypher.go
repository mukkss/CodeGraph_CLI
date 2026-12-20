package export

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var nonAlphaNum = regexp.MustCompile(`[^A-Za-z0-9_]`)

// WriteCypher exports the graph as Neo4j Cypher MERGE statements.
// Direct translation of Python's to_cypher().
func WriteCypher(nodes []VisNode, edges []VisEdge, outputPath string) error {
	var b strings.Builder
	b.WriteString("// CodeGraph Cypher export\n\n")

	// Nodes
	for _, n := range nodes {
		label := cypherEscape(n.Label)
		id := cypherEscape(n.ID)
		// Sanitize node label to valid Cypher label (alphanumeric + underscore)
		kindupper := ""
		if n.Kind != "" {
			kindupper = strings.ToUpper(n.Kind[:1]) + strings.ToLower(n.Kind[1:])
		}
		ftype := nonAlphaNum.ReplaceAllString(kindupper, "")
		if ftype == "" || !isAlpha(ftype[0]) {
			ftype = "Entity"
		}
		b.WriteString(fmt.Sprintf("MERGE (n:%s {id: '%s', label: '%s'});\n", ftype, id, label))
	}

	b.WriteString("\n")

	// Edges
	for _, e := range edges {
		from := cypherEscape(e.From)
		to := cypherEscape(e.To)
		rel := nonAlphaNum.ReplaceAllString(strings.ToUpper(e.Relation), "_")
		if rel == "" {
			rel = "CALLS"
		}
		conf := cypherEscape(e.Confidence)
		b.WriteString(fmt.Sprintf(
			"MATCH (a {id: '%s'}), (b {id: '%s'}) MERGE (a)-[:%s {confidence: '%s'}]->(b);\n",
			from, to, rel, conf,
		))
	}

	return os.WriteFile(outputPath, []byte(b.String()), 0644)
}

// cypherEscape escapes a string for safe embedding in a Cypher single-quoted literal.
// Identical to Python's _cypher_escape().
func cypherEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `\'`)
	return s
}

func isAlpha(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}
