package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
	"github.com/spf13/cobra"
)

// checkmark / warning helpers
func ok(msg string)   { fmt.Printf("  \u2713 %s\n", msg) }
func skip(msg string) { fmt.Printf("  \u2013 %s\n", msg) }

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize CodeGraph in the current repository",
	Long:  `Sets up the .codegraph/ directory, config, state, log file, and .gitignore entry.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Initializing CodeGraph...")
		fmt.Println()

		// ── 1. Migrate legacy root-level config ──────────────────────────────
		migrated, err := config.MigrateLegacy()
		if err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
		if migrated {
			ok("Migrated .codegraph.yaml → .codegraph/config.yaml")
		}

		// ── 2. Create .codegraph/ directory ──────────────────────────────────
		dirCreated := false
		if _, err := os.Stat(config.Dir); os.IsNotExist(err) {
			if err := os.MkdirAll(config.Dir, 0755); err != nil {
				return fmt.Errorf("failed to create %s: %w", config.Dir, err)
			}
			dirCreated = true
		}
		if dirCreated {
			ok("Created " + config.Dir + "/")
		} else {
			skip(config.Dir + "/ already exists")
		}

		// ── 3. Create config.yaml ─────────────────────────────────────────────
		cfgCreated, err := config.CreateDefault()
		if err != nil {
			return fmt.Errorf("failed to create config: %w", err)
		}
		if cfgCreated {
			ok("Created " + config.ConfigPath())
		} else {
			skip(config.ConfigPath() + " already exists")
		}

		// ── 4. Create state.yaml ──────────────────────────────────────────────
		statePath := config.StatePath()
		stateCreated := false
		if _, err := os.Stat(statePath); os.IsNotExist(err) {
			content := fmt.Sprintf("initialized_at: %s\nversion: %s\n",
				time.Now().UTC().Format(time.RFC3339), Version)
			if err := os.WriteFile(statePath, []byte(content), 0644); err != nil {
				return fmt.Errorf("failed to create state file: %w", err)
			}
			stateCreated = true
		}
		if stateCreated {
			ok("Created " + statePath)
		} else {
			skip(statePath + " already exists")
		}

		// ── 5. Initialize graph database ──────────────────────────────────────
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
		if err := store.InitDB(cfg.DBPath); err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		ok("Initialized database at " + cfg.DBPath)

		// ── 6. Create log file ────────────────────────────────────────────────
		logPath := config.LogPath()
		logCreated := false
		if _, err := os.Stat(logPath); os.IsNotExist(err) {
			line := fmt.Sprintf("[INFO] CodeGraph initialized at %s\n",
				time.Now().UTC().Format(time.RFC3339))
			if err := os.WriteFile(logPath, []byte(line), 0644); err != nil {
				return fmt.Errorf("failed to create log file: %w", err)
			}
			logCreated = true
		}
		if logCreated {
			ok("Created " + logPath)
		} else {
			skip(logPath + " already exists")
		}

		// ── 7. Update .gitignore ──────────────────────────────────────────────
		entry := config.Dir + "/"
		gitignoreUpdated, err := ensureGitignore(entry)
		if err != nil {
			return fmt.Errorf("failed to update .gitignore: %w", err)
		}
		if gitignoreUpdated {
			ok("Added " + entry + " to .gitignore")
		} else {
			skip(".gitignore already contains " + entry)
		}

		fmt.Println()
		fmt.Println("✓ CodeGraph initialized successfully.")
		fmt.Printf("  Run 'codegraph build' to index your repository.\n")
		return nil
	},
}

// ensureGitignore appends entry to .gitignore if not already present.
// Creates .gitignore if it does not exist. Returns true if a change was made.
func ensureGitignore(entry string) (bool, error) {
	const gitignorePath = ".gitignore"

	// Read existing content if file exists
	if data, err := os.ReadFile(gitignorePath); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(data)))
		for scanner.Scan() {
			if strings.TrimSpace(scanner.Text()) == entry {
				return false, nil // already present
			}
		}
		// Append — ensure we start on a new line
		suffix := ""
		if len(data) > 0 && data[len(data)-1] != '\n' {
			suffix = "\n"
		}
		f, err := os.OpenFile(gitignorePath, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return false, err
		}
		defer f.Close()
		_, err = fmt.Fprintf(f, "%s%s\n", suffix, entry)
		return err == nil, err
	}

	// Create fresh .gitignore
	err := os.WriteFile(gitignorePath, []byte(entry+"\n"), 0644)
	return err == nil, err
}

func init() {
	rootCmd.AddCommand(initCmd)
}
