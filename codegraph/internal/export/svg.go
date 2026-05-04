package export

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
)

const (
	svgWidth    = 1800
	svgHeight   = 1200
	frIterations = 300
	frSeed       = 42
)

// WriteSVG exports the graph as a static SVG file using a pure Go
// Fruchterman-Reingold force-directed layout (seed 42, 300 iterations).
// This mirrors Python's to_svg() which uses matplotlib + spring_layout.
func WriteSVG(nodes []VisNode, edges []VisEdge, outputPath string) error {
	if len(nodes) == 0 {
		return os.WriteFile(outputPath, []byte(emptySVG()), 0644)
	}

	pos := fruchtermanReingold(nodes, edges)

	var b strings.Builder

	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		svgWidth, svgHeight, svgWidth, svgHeight))

	// Dark background
	b.WriteString(fmt.Sprintf(`  <rect width="%d" height="%d" fill="#1a1a2e"/>`, svgWidth, svgHeight) + "\n")

	// Build node position index by ID
	posIdx := make(map[string][2]float64, len(nodes))
	for i, n := range nodes {
		posIdx[n.ID] = pos[i]
	}

	// Edges
	for _, e := range edges {
		p1, ok1 := posIdx[e.From]
		p2, ok2 := posIdx[e.To]
		if !ok1 || !ok2 {
			continue
		}
		strokeDash := ""
		opacity := "0.6"
		if e.Dashes {
			strokeDash = ` stroke-dasharray="5,4"`
			opacity = "0.3"
		}
		b.WriteString(fmt.Sprintf(
			`  <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#aaaaaa" stroke-width="0.8" opacity="%s"%s/>`+"\n",
			p1[0], p1[1], p2[0], p2[1], opacity, strokeDash,
		))
	}

	// Nodes
	maxDeg := 1
	for _, n := range nodes {
		if n.Degree > maxDeg {
			maxDeg = n.Degree
		}
	}

	for i, n := range nodes {
		p := pos[i]
		radius := 5.0 + 15.0*(float64(n.Degree)/float64(maxDeg))
		b.WriteString(fmt.Sprintf(
			`  <circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" opacity="0.9"/>`,
			p[0], p[1], radius, n.Color,
		) + "\n")
		// Label for high-degree nodes
		if n.FontSize > 0 {
			b.WriteString(fmt.Sprintf(
				`  <text x="%.1f" y="%.1f" font-family="sans-serif" font-size="9" fill="white" text-anchor="middle" dy="-7">%s</text>`,
				p[0], p[1], svgText(n.Label),
			) + "\n")
		}
	}

	// Community legend (top-left)
	seen := map[int]bool{}
	legendY := 20
	b.WriteString(`  <text x="14" y="16" font-family="sans-serif" font-size="11" fill="#aaaaaa">Communities</text>` + "\n")
	for _, n := range nodes {
		if seen[n.Community] {
			continue
		}
		seen[n.Community] = true
		legendY += 18
		b.WriteString(fmt.Sprintf(
			`  <circle cx="22" cy="%d" r="5" fill="%s"/>`,
			legendY, n.Color,
		) + "\n")
		b.WriteString(fmt.Sprintf(
			`  <text x="32" y="%d" font-family="sans-serif" font-size="10" fill="#cccccc">%s</text>`,
			legendY+4, svgText(n.CommunityName),
		) + "\n")
		if legendY > svgHeight-30 {
			break
		}
	}

	b.WriteString("</svg>\n")
	return os.WriteFile(outputPath, []byte(b.String()), 0644)
}

// fruchtermanReingold computes 2D positions using the Fruchterman-Reingold algorithm.
// Returns positions in [margin, width-margin] x [margin, height-margin] space.
func fruchtermanReingold(nodes []VisNode, edges []VisEdge) [][2]float64 {
	n := len(nodes)
	margin := 80.0
	W := float64(svgWidth) - 2*margin
	H := float64(svgHeight) - 2*margin

	// Index node ID → index
	idx := make(map[string]int, n)
	for i, node := range nodes {
		idx[node.ID] = i
	}

	// Initialise with seeded random positions
	r := rand.New(rand.NewSource(frSeed))
	pos := make([][2]float64, n)
	for i := range pos {
		pos[i] = [2]float64{r.Float64() * W, r.Float64() * H}
	}

	k := math.Sqrt(W * H / float64(n+1))
	temp := W / 10.0 // initial temperature

	for iter := 0; iter < frIterations; iter++ {
		disp := make([][2]float64, n)

		// Repulsive forces between all pairs
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				dx := pos[i][0] - pos[j][0]
				dy := pos[i][1] - pos[j][1]
				dist := math.Sqrt(dx*dx+dy*dy) + 0.01
				force := k * k / dist
				disp[i][0] += dx / dist * force
				disp[i][1] += dy / dist * force
				disp[j][0] -= dx / dist * force
				disp[j][1] -= dy / dist * force
			}
		}

		// Attractive forces along edges
		for _, e := range edges {
			i, oki := idx[e.From]
			j, okj := idx[e.To]
			if !oki || !okj || i == j {
				continue
			}
			dx := pos[i][0] - pos[j][0]
			dy := pos[i][1] - pos[j][1]
			dist := math.Sqrt(dx*dx+dy*dy) + 0.01
			force := dist * dist / k
			disp[i][0] -= dx / dist * force
			disp[i][1] -= dy / dist * force
			disp[j][0] += dx / dist * force
			disp[j][1] += dy / dist * force
		}

		// Apply displacements clamped to temperature
		for i := range pos {
			dx, dy := disp[i][0], disp[i][1]
			mag := math.Sqrt(dx*dx+dy*dy) + 0.01
			clamp := math.Min(mag, temp)
			pos[i][0] += dx / mag * clamp
			pos[i][1] += dy / mag * clamp
			// Clamp to canvas
			pos[i][0] = math.Max(0, math.Min(W, pos[i][0]))
			pos[i][1] = math.Max(0, math.Min(H, pos[i][1]))
		}

		// Cool temperature
		temp *= 0.95
	}

	// Shift by margin
	out := make([][2]float64, n)
	for i, p := range pos {
		out[i] = [2]float64{p[0] + margin, p[1] + margin}
	}
	return out
}

func svgText(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

func emptySVG() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="400" height="200">
  <rect width="400" height="200" fill="#1a1a2e"/>
  <text x="200" y="100" font-family="sans-serif" font-size="14" fill="#aaaaaa" text-anchor="middle">Empty graph</text>
</svg>`
}
