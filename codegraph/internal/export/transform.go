package export

import (
	"html"
	"math"
	"sort"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// CommunityColors is the canonical color palette — identical to the Python reference.
var CommunityColors = []string{
	"#4E79A7", "#F28E2B", "#E15759", "#76B7B2", "#59A14F",
	"#EDC948", "#B07AA1", "#FF9DA7", "#9C755F", "#BAB0AC",
}

// VisNode is the visualization-ready node representation.
type VisNode struct {
	ID            string
	Label         string
	Size          float64 // 10 + 30*(degree/maxDegree)
	Color         string  // hex from CommunityColors
	FontSize      int     // 12 if high-degree, 0 otherwise (label hidden)
	Title         string  // HTML-escaped for tooltip
	Community     int
	CommunityName string
	FilePath      string
	Kind          string // function / struct / file / etc.
	Degree        int
}

// VisEdge is the visualization-ready edge representation.
type VisEdge struct {
	From       string
	To         string
	Title      string  // "CALLS [EXTRACTED]"
	Dashes     bool    // true for non-EXTRACTED
	Width      float64 // 2.0 EXTRACTED, 1.0 otherwise
	Opacity    float64 // 0.7 EXTRACTED, 0.35 otherwise
	Relation   string
	Confidence string
}

// LegendEntry is one community entry for the HTML sidebar legend.
type LegendEntry struct {
	CID   int
	Color string
	Label string
	Count int
}

// BuildVisGraph transforms raw store data into visualization-ready nodes and edges.
// It also returns the community legend entries.
func BuildVisGraph(
	symbols []store.Symbol,
	rawEdges [][2]string,
	communities map[int][]string,
) (nodes []VisNode, edges []VisEdge, legend []LegendEntry) {

	// Build node community lookup: name → communityID
	nodeCommunity := make(map[string]int, len(symbols))
	for cid, members := range communities {
		for _, m := range members {
			nodeCommunity[m] = cid
		}
	}

	// Build degree map from edges
	degree := make(map[string]int, len(symbols))
	for _, e := range rawEdges {
		degree[e[0]]++
		degree[e[1]]++
	}
	maxDeg := 1
	for _, d := range degree {
		if d > maxDeg {
			maxDeg = d
		}
	}

	// Build nodes
	for _, sym := range symbols {
		cid := nodeCommunity[sym.Name]
		color := CommunityColors[cid%len(CommunityColors)]
		deg := degree[sym.Name]
		size := 10.0 + 30.0*(float64(deg)/float64(maxDeg))

		fontSize := 0
		if float64(deg) >= float64(maxDeg)*0.15 {
			fontSize = 12
		}

		commName := communityName(cid)

		nodes = append(nodes, VisNode{
			ID:            sym.Name,
			Label:         sanitizeLabel(sym.Name),
			Size:          math.Round(size*10) / 10,
			Color:         color,
			FontSize:      fontSize,
			Title:         html.EscapeString(sanitizeLabel(sym.Name)),
			Community:     cid,
			CommunityName: commName,
			FilePath:      sym.Path,
			Kind:          sym.Kind,
			Degree:        deg,
		})
	}

	// Sort nodes by name for determinism
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].ID < nodes[j].ID
	})

	// Build edges
	for _, e := range rawEdges {
		edges = append(edges, VisEdge{
			From:       e[0],
			To:         e[1],
			Title:      html.EscapeString("CALLS [EXTRACTED]"),
			Dashes:     false,
			Width:      2.0,
			Opacity:    0.7,
			Relation:   "CALLS",
			Confidence: "EXTRACTED",
		})
	}

	// Build legend sorted by community ID
	cids := make([]int, 0, len(communities))
	for cid := range communities {
		cids = append(cids, cid)
	}
	sort.Ints(cids)
	for _, cid := range cids {
		color := CommunityColors[cid%len(CommunityColors)]
		legend = append(legend, LegendEntry{
			CID:   cid,
			Color: color,
			Label: html.EscapeString(communityName(cid)),
			Count: len(communities[cid]),
		})
	}

	return nodes, edges, legend
}

// sanitizeLabel strips control characters and trims whitespace.
func sanitizeLabel(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 32 && r != 127 {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// communityName returns a human-readable name for a community ID.
func communityName(cid int) string {
	return "Community " + itoa(cid)
}

// itoa converts int to string without importing strconv everywhere.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
