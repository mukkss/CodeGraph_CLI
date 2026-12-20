package cmd

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/pathfind"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

var pathJSON bool
var pathUndirected bool

var pathCmd = &cobra.Command{
	Use:   "path [from] [to]",
	Short: "Find the shortest call chain between two symbols",
	Long: `Finds the shortest chain of call edges from one symbol to another.

By default only outgoing call edges are followed (from calls ... calls to).
Use --undirected to follow edges in either direction.

Exits non-zero when no path exists.

Examples:
  codegraph path Entry Leaf
  codegraph path Leaf Entry --undirected
  codegraph path Entry Leaf --json`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		from, to := args[0], args[1]

		if _, err := store.DB(); err != nil {
			return fmt.Errorf("database not found. Have you run 'codegraph init' and 'codegraph build'?")
		}

		g, err := store.LoadPathGraph()
		if err != nil {
			return err
		}
		locations := g.Locations

		chain, err := pathfind.Find(g.Nodes, g.Edges, from, to, pathUndirected)
		if err != nil {
			if errors.Is(err, pathfind.ErrUnknownSymbol) {
				return fmt.Errorf("%w. Run 'codegraph build' to refresh", err)
			}
			return err
		}

		if pathJSON {
			type hop struct {
				Symbol string `json:"symbol"`
				File   string `json:"file"`
				Line   int    `json:"line"`
			}
			out := struct {
				From       string `json:"from"`
				To         string `json:"to"`
				Undirected bool   `json:"undirected"`
				Hops       int    `json:"hops"`
				Path       []hop  `json:"path"`
			}{From: from, To: to, Undirected: pathUndirected, Hops: len(chain) - 1}
			for _, name := range chain {
				loc := locations[name]
				out.Path = append(out.Path, hop{Symbol: name, File: loc.Path, Line: loc.Line})
			}
			data, _ := json.MarshalIndent(out, "", "  ")
			fmt.Println(string(data))
			return nil
		}

		fmt.Printf("Path from %s to %s (%d hop(s))\n", from, to, len(chain)-1)
		for i, name := range chain {
			loc := locations[name]
			fmt.Printf("  %d. %s  (%s:%d)\n", i+1, name, loc.Path, loc.Line)
		}
		return nil
	},
}

func init() {
	pathCmd.Flags().BoolVar(&pathJSON, "json", false, "Output as JSON")
	pathCmd.Flags().BoolVar(&pathUndirected, "undirected", false, "Follow call edges in either direction")
	rootCmd.AddCommand(pathCmd)
}
