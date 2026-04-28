package security

import (
	"fmt"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

type Vulnerability struct {
	Type        string   // e.g. "Unprotected Path"
	Target      string   // The sensitive symbol
	Path        []string // The path from an entry point to the sensitive symbol
	Description string
}

type ScanReport struct {
	Vulnerabilities []Vulnerability
	TotalSensitive  int
	TotalAuth       int
}

func Scan() (*ScanReport, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	edges, err := store.GetAllCallEdges()
	if err != nil {
		return nil, err
	}

	// Build adjacency list (forward and backward)
	adj := map[string][]string{}
	revAdj := map[string][]string{}
	for _, e := range edges {
		adj[e.Caller] = append(adj[e.Caller], e.Callee)
		revAdj[e.Callee] = append(revAdj[e.Callee], e.Caller)
	}

	// Identify Sensitive and Auth nodes
	sensitiveNodes := []string{}
	authNodes := map[string]bool{}

	// Get all symbol names
	allSymbols, err := store.ListSymbols()
	if err != nil {
		return nil, err
	}

	for _, s := range allSymbols {
		nameLower := strings.ToLower(s.Name)
		
		isSensitive := false
		for _, p := range cfg.Security.SensitivePatterns {
			if strings.Contains(nameLower, strings.ToLower(p)) {
				isSensitive = true
				break
			}
		}
		if isSensitive {
			sensitiveNodes = append(sensitiveNodes, s.Name)
		}

		isAuth := false
		for _, p := range cfg.Security.AuthPatterns {
			if strings.Contains(nameLower, strings.ToLower(p)) {
				isAuth = true
				break
			}
		}
		if isAuth {
			authNodes[s.Name] = true
		}
	}

	report := &ScanReport{
		TotalSensitive: len(sensitiveNodes),
		TotalAuth:      len(authNodes),
	}

	// Find Unprotected Paths
	for _, target := range sensitiveNodes {
		paths := findUnprotectedPaths(target, revAdj, authNodes)
		report.Vulnerabilities = append(report.Vulnerabilities, paths...)
	}

	return report, nil
}

func findUnprotectedPaths(target string, revAdj map[string][]string, authNodes map[string]bool) []Vulnerability {
	var vulns []Vulnerability

	// If the target itself is an auth node, it's considered protected at the source
	if authNodes[target] {
		return nil
	}

	// Use BFS to find paths to "Roots" (nodes with no callers or entry points)
	// that don't pass through an auth node.
	type step struct {
		node string
		path []string
	}

	queue := []step{{node: target, path: []string{target}}}
	visited := map[string]bool{target: true}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		callers := revAdj[curr.node]
		
		// If this is a root (no callers), report the vulnerability
		if len(callers) == 0 {
			vulns = append(vulns, Vulnerability{
				Type:        "Unprotected Entry Point",
				Target:      target,
				Path:        reversePath(curr.path),
				Description: fmt.Sprintf("Sensitive symbol %q is reachable from entry point %q without authentication.", target, curr.node),
			})
			continue
		}

		for _, caller := range callers {
			if visited[caller] || authNodes[caller] {
				continue
			}
			visited[caller] = true
			
			newPath := make([]string, len(curr.path)+1)
			copy(newPath, curr.path)
			newPath[len(curr.path)] = caller
			
			queue = append(queue, step{node: caller, path: newPath})
		}
	}

	return vulns
}

func reversePath(p []string) []string {
	out := make([]string, len(p))
	for i, v := range p {
		out[len(p)-1-i] = v
	}
	return out
}

func RenderReport(r *ScanReport) string {
	var sb strings.Builder

	sb.WriteString("╔═══════════════════=══════════════════╗\n")
	sb.WriteString("║     CodeGraph Structural Security    ║\n")
	sb.WriteString("╚══════════════════════════════════════╝\n\n")

	sb.WriteString(fmt.Sprintf("Scanning for paths to %d sensitive symbols using %d auth patterns...\n\n", r.TotalSensitive, r.TotalAuth))

	if len(r.Vulnerabilities) == 0 {
		sb.WriteString("✓ No unprotected sensitive paths detected.\n")
	} else {
		sb.WriteString(fmt.Sprintf("✗ UNPROTECTED PATHS (%d found):\n", len(r.Vulnerabilities)))
		for i, v := range r.Vulnerabilities {
			sb.WriteString(fmt.Sprintf("\n  [%d] %s\n", i+1, v.Type))
			sb.WriteString(fmt.Sprintf("      Target: %s\n", v.Target))
			sb.WriteString(fmt.Sprintf("      Path:   %s\n", strings.Join(v.Path, " → ")))
			sb.WriteString(fmt.Sprintf("      %s\n", v.Description))
		}
	}

	sb.WriteString("\n")
	if len(r.Vulnerabilities) > 0 {
		sb.WriteString(fmt.Sprintf("⚠ Found %d security risks. Review access control logic at entry points.\n", len(r.Vulnerabilities)))
	} else {
		sb.WriteString("✓ All sensitive paths appear to be protected by authentication patterns.\n")
	}

	return sb.String()
}
