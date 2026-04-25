package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/logger"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Auto-update the graph on file changes",
	Long: `Watches the repository for file changes and automatically triggers
an incremental graph rebuild when source files are modified.

The graph is updated within milliseconds of saving a file,
keeping your AI assistant's context always fresh.

Press Ctrl+C to stop watching.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Build ignored dirs set
		ignored := map[string]bool{}
		for _, item := range cfg.Ignore {
			ignored[item] = true
		}

		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			return fmt.Errorf("failed to create watcher: %w", err)
		}
		defer watcher.Close()

		// Walk the repo and add all non-ignored directories
		root, _ := os.Getwd()
		err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if info.IsDir() {
				if ignored[info.Name()] {
					return filepath.SkipDir
				}
				return watcher.Add(path)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("failed to set up directory watchers: %w", err)
		}

		fmt.Println("CodeGraph Watch Mode — press Ctrl+C to stop")
		fmt.Printf("Watching %s\n\n", root)

		// Debounce: collect events for 300ms before triggering rebuild
		var debounceTimer *time.Timer
		debounce := 300 * time.Millisecond

		// Handle OS signals for clean shutdown
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

		triggerBuild := func() {
			fmt.Printf("[%s] Changes detected — rebuilding graph...\n", time.Now().Format("15:04:05"))
			exe, err := os.Executable()
			if err != nil {
				exe = "codegraph"
			}
			buildCmd := exec.Command(exe, "build")
			buildCmd.Stdout = os.Stdout
			buildCmd.Stderr = os.Stderr
			if err := buildCmd.Run(); err != nil {
				logger.Log.Error().Err(err).Msg("incremental build failed")
			} else {
				fmt.Printf("[%s] Graph updated ✓\n\n", time.Now().Format("15:04:05"))
			}
		}

		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return nil
				}

				// Only react to source file writes/creates/renames
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) || event.Has(fsnotify.Rename) {
					ext := filepath.Ext(event.Name)
					if isSourceExt(ext) {
						if debounceTimer != nil {
							debounceTimer.Stop()
						}
						debounceTimer = time.AfterFunc(debounce, triggerBuild)
					}
				}

			case err, ok := <-watcher.Errors:
				if !ok {
					return nil
				}
				logger.Log.Warn().Err(err).Msg("watcher error")

			case <-sigCh:
				fmt.Println("\nWatch mode stopped.")
				return nil
			}
		}
	},
}

// isSourceExt returns true for file extensions we care about.
func isSourceExt(ext string) bool {
	switch ext {
	case ".go", ".py", ".ts", ".tsx", ".js", ".jsx", ".java", ".rs", ".rb", ".php":
		return true
	}
	return false
}

func init() {
	rootCmd.AddCommand(watchCmd)
}
