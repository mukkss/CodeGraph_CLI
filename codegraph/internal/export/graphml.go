package export

import (
	"encoding/xml"
	"fmt"
	"os"
)

// WriteGraphML exports the graph as GraphML XML, compatible with Gephi and yEd.
// Community IDs are written as a node attribute so Gephi can colour by community.
func WriteGraphML(nodes []VisNode, edges []VisEdge, outputPath string) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := xml.NewEncoder(f)
	enc.Indent("", "  ")

	// XML header
	f.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")

	// <graphml> root
	f.WriteString(`<graphml xmlns="http://graphml.graphdrawing.org/graphml"` + "\n")
	f.WriteString(`         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"` + "\n")
	f.WriteString(`         xsi:schemaLocation="http://graphml.graphdrawing.org/graphml http://graphml.graphdrawing.org/graphml/1.0/graphml.xsd">` + "\n")

	// Key declarations
	keys := []struct{ id, forEl, attrName, attrType string }{
		{"d_label", "node", "label", "string"},
		{"d_kind", "node", "kind", "string"},
		{"d_file", "node", "file_path", "string"},
		{"d_community", "node", "community", "int"},
		{"d_degree", "node", "degree", "int"},
		{"d_relation", "edge", "relation", "string"},
		{"d_confidence", "edge", "confidence", "string"},
	}
	for _, k := range keys {
		fmt.Fprintf(f, "  <key id=%q for=%q attr.name=%q attr.type=%q/>\n",
			k.id, k.forEl, k.attrName, k.attrType)
	}

	f.WriteString("  <graph id=\"G\" edgedefault=\"directed\">\n")

	// Nodes
	for _, n := range nodes {
		fmt.Fprintf(f, "    <node id=%q>\n", xmlEscape(n.ID))
		writeData(f, "d_label", n.Label)
		writeData(f, "d_kind", n.Kind)
		writeData(f, "d_file", n.FilePath)
		writeData(f, "d_community", itoa(n.Community))
		writeData(f, "d_degree", itoa(n.Degree))
		f.WriteString("    </node>\n")
	}

	// Edges
	for i, e := range edges {
		fmt.Fprintf(f, "    <edge id=\"e%d\" source=%q target=%q>\n", i, xmlEscape(e.From), xmlEscape(e.To))
		writeData(f, "d_relation", e.Relation)
		writeData(f, "d_confidence", e.Confidence)
		f.WriteString("    </edge>\n")
	}

	f.WriteString("  </graph>\n")
	f.WriteString("</graphml>\n")

	return enc.Flush()
}

func writeData(f *os.File, key, value string) {
	fmt.Fprintf(f, "      <data key=%q>%s</data>\n", key, xmlEscape(value))
}

func xmlEscape(s string) string {
	out, _ := xml.Marshal(s)
	// xml.Marshal wraps in <string>...</string>, strip that
	if len(out) > 17 {
		return string(out[8 : len(out)-9])
	}
	return s
}
