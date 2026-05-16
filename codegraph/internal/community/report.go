package community

import (
	"fmt"
	"sort"
	"strings"
)

// RenderReport generates a textual representation of the architectural modules.
func RenderReport(clusters map[int][]string, scores map[int]float64) string {
	var sb strings.Builder
	sb.WriteString("Architectural Module Analysis:\n")
	sb.WriteString(strings.Repeat("─", 40) + "\n")

	if len(clusters) == 0 {
		sb.WriteString("No functional modules identified. Graph might be too sparse.\n")
		return sb.String()
	}

	// Sort communities by size then score
	var cids []int
	for cid := range clusters {
		cids = append(cids, cid)
	}
	sort.Slice(cids, func(i, j int) bool {
		li, lj := len(clusters[cids[i]]), len(clusters[cids[j]])
		if li != lj {
			return li > lj
		}
		return scores[cids[i]] > scores[cids[j]]
	})

	for _, cid := range cids {
		nodes := clusters[cid]
		name := NameCommunity(nodes)
		score := scores[cid]

		sb.WriteString(fmt.Sprintf("[%s] (size: %d, cohesion: %.2f)\n", name, len(nodes), score))
		
		// Print top 3 members
		limit := 3
		if len(nodes) < limit {
			limit = len(nodes)
		}
		for i := 0; i < limit; i++ {
			sb.WriteString(fmt.Sprintf("  - %s\n", nodes[i]))
		}
		if len(nodes) > limit {
			sb.WriteString(fmt.Sprintf("  ... and %d more\n", len(nodes)-limit))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
