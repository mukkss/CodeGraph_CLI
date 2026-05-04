package cmd

import (
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/community"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/export"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export the code graph to various formats",
	Long: `Exports the code graph (with community detection) to a chosen format.

Formats:
  html     Interactive vis.js visualization (default)
  json     Node-link JSON (machine-readable)
  graphml  Gephi-compatible GraphML
  svg      Static SVG (force-directed layout)
  cypher   Neo4j Cypher MERGE statements

Examples:
  codegraph export
  codegraph export --format html --output graph.html
  codegraph export --format json
  codegraph export --format graphml --output myproject.graphml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		format, _ := cmd.Flags().GetString("format")
		outputPath, _ := cmd.Flags().GetString("output")
		force, _ := cmd.Flags().GetBool("force")
		maxNodes, _ := cmd.Flags().GetInt("max-nodes")

		// Apply default output filenames
		if outputPath == "" {
			switch format {
			case "json":
				outputPath = "codegraph.json"
			case "graphml":
				outputPath = "codegraph.graphml"
			case "svg":
				outputPath = "codegraph.svg"
			case "cypher":
				outputPath = "codegraph.cypher"
			default:
				outputPath = "codegraph.html"
				format = "html"
			}
		}
		if format == "" {
			format = "html"
		}

		// 1. Load symbols from store
		symbols, err := store.ListSymbols()
		if err != nil {
			return fmt.Errorf("failed to load symbols: %w\n\nHave you run 'codegraph init' and 'codegraph build'?", err)
		}
		if len(symbols) == 0 {
			return fmt.Errorf("no symbols found in the graph. Run 'codegraph build' first")
		}

		// 2. Load edges from store
		rawEdges, err := store.GetAllEdges()
		if err != nil {
			return fmt.Errorf("failed to load edges: %w", err)
		}

		// 3. Build community graph and detect communities
		nodeNames := make([]string, len(symbols))
		for i, s := range symbols {
			nodeNames[i] = s.Name
		}
		g := community.BuildGraph(nodeNames, rawEdges)
		communities := community.DetectCommunities(g)

		// 4. Transform to visualization-ready data
		nodes, edges, legend := export.BuildVisGraph(symbols, rawEdges, communities)

		// 5. Apply --max-nodes guard for HTML
		if format == "html" && maxNodes > 0 && len(nodes) > maxNodes {
			return fmt.Errorf("graph has %d nodes, exceeds --max-nodes %d. Use --format json to export the full graph", len(nodes), maxNodes)
		}

		// 6. Dispatch to the correct writer
		switch format {
		case "html":
			if err := export.WriteHTML(nodes, edges, legend, communities, outputPath); err != nil {
				return err
			}
		case "json":
			if err := export.WriteJSON(nodes, edges, outputPath, force); err != nil {
				return err
			}
		case "graphml":
			if err := export.WriteGraphML(nodes, edges, outputPath); err != nil {
				return err
			}
		case "svg":
			if err := export.WriteSVG(nodes, edges, outputPath); err != nil {
				return err
			}
		case "cypher":
			if err := export.WriteCypher(nodes, edges, outputPath); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown format %q. Supported: html, json, graphml, svg, cypher", format)
		}

		fmt.Printf("Exported %d nodes, %d edges → %s\n", len(nodes), len(edges), outputPath)
		return nil
	},
}

func init() {
	exportCmd.Flags().StringP("format", "f", "html", "Output format: html, json, graphml, svg, cypher")
	exportCmd.Flags().StringP("output", "o", "", "Output file path (default: codegraph.<format>)")
	exportCmd.Flags().Bool("force", false, "Overwrite existing file even if new graph is smaller (JSON only)")
	exportCmd.Flags().Int("max-nodes", export.MaxNodesForViz, "Maximum nodes for HTML visualization")
	rootCmd.AddCommand(exportCmd)
}
