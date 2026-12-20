package cmd

import (
	"fmt"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/community"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/diffimpact"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/drift"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/security"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

var auditArchitecture bool
var auditSecurity bool
var auditModules bool
var auditDiff string
var auditDiffWorktree bool
var auditJSON bool

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Run comprehensive codebase health and security checks",
	Long: `Performs a full structural audit of the repository, including:
  • Architectural Drift: Circular dependencies, God files, and coupling.
  • Security Scan: Unprotected entry points to sensitive symbols.

By default, both checks are performed.

With --diff <base-ref>, only the diff-aware impact report is produced:
changed files, changed symbols, and the callers and dependents they affect.
Examples:
  codegraph audit --diff main
  codegraph audit --diff HEAD~1 --include-worktree --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if auditDiff != "" {
			return runDiffAudit(auditDiff, auditDiffWorktree, auditJSON)
		}
		if auditJSON {
			return fmt.Errorf("--json is only supported together with --diff")
		}
		if auditDiffWorktree {
			return fmt.Errorf("--include-worktree requires --diff")
		}

		// If neither flag is set, run both
		runAll := !auditArchitecture && !auditSecurity && !auditModules

		if runAll || auditArchitecture {
			fmt.Println("Running Architectural Audit...")
			report, err := drift.Analyze()
			if err != nil {
				return fmt.Errorf("architecture audit failed: %w", err)
			}
			fmt.Print(drift.RenderReport(report))
			fmt.Println()
		}

		if runAll || auditModules {
			fmt.Println("Analyzing Functional Modules...")
			symbols, _ := store.ListSymbols()
			edges, _ := store.GetAllEdges()

			var nodeNames []string
			for _, s := range symbols {
				nodeNames = append(nodeNames, s.QualifiedName)
			}

			g := community.BuildGraph(nodeNames, edges)
			clusters := community.DetectCommunities(g)
			scores := community.ScoreAll(g, clusters)

			fmt.Print(community.RenderReport(clusters, scores))
			fmt.Println()
		}

		if runAll || auditSecurity {
			fmt.Println("Running Security Audit...")
			report, err := security.Scan()
			if err != nil {
				return fmt.Errorf("security audit failed: %w", err)
			}
			fmt.Print(security.RenderReport(report))
			fmt.Println()
		}

		fmt.Println(strings.Repeat("─", 40))
		fmt.Println("Audit Complete.")
		return nil
	},
}

// runDiffAudit reports the impact radius of files changed since base.
func runDiffAudit(base string, includeWorktree, asJSON bool) error {
	report, err := diffimpact.Analyze(".", base, includeWorktree)
	if err != nil {
		return fmt.Errorf("diff impact analysis failed: %w", err)
	}
	if asJSON {
		data, err := diffimpact.RenderJSON(report, base)
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}
	fmt.Print(diffimpact.RenderText(report, base))
	return nil
}

func init() {
	auditCmd.Flags().BoolVar(&auditArchitecture, "arch", false, "Run only architectural drift analysis")
	auditCmd.Flags().BoolVar(&auditSecurity, "security", false, "Run only structural security scan")
	auditCmd.Flags().BoolVar(&auditModules, "modules", false, "Analyze functional modules (communities)")
	auditCmd.Flags().StringVar(&auditDiff, "diff", "", "Diff-aware impact analysis: report callers affected by files changed since <base-ref> (e.g. main)")
	auditCmd.Flags().BoolVar(&auditDiffWorktree, "include-worktree", false, "With --diff, also include uncommitted and untracked changes")
	auditCmd.Flags().BoolVar(&auditJSON, "json", false, "With --diff, output the report as JSON")
	rootCmd.AddCommand(auditCmd)
}
