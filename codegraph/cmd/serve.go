package cmd

import (
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/logger"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/mcp"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server for AI IDE integration",
	Long: `Starts the CodeGraph MCP (Model Context Protocol) server over stdio.
If --watch is provided, it also monitors the repository for file changes
and automatically updates the graph in the background.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		watch, _ := cmd.Flags().GetBool("watch")

		if watch {
			go func() {
				if err := runWatcher(); err != nil {
					logger.Log.Error().Err(err).Msg("watcher failed")
				}
			}()
		}

		return mcp.Serve()
	},
}

func init() {
	serveCmd.Flags().Bool("watch", false, "Auto-update the graph on file changes in the background")
	rootCmd.AddCommand(serveCmd)
}

func runWatcher() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ignored := map[string]bool{}
	for _, item := range cfg.Ignore {
		ignored[item] = true
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	root, _ := os.Getwd()
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err == nil && info.IsDir() && !ignored[info.Name()] {
			return watcher.Add(path)
		}
		return nil
	})

	var debounceTimer *time.Timer
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) || event.Has(fsnotify.Rename) {
				if isSupportedExtension(filepath.Ext(event.Name)) {
					if debounceTimer != nil {
						debounceTimer.Stop()
					}
					debounceTimer = time.AfterFunc(300*time.Millisecond, func() {
						exe, _ := os.Executable()
						exec.Command(exe, "build").Run()
						logger.Log.Info().Msg("background graph update complete")
					})
				}
			}
		case <-sigCh:
			return nil
		}
	}
}

func isSupportedExtension(ext string) bool {
	switch ext {
	case ".go", ".py", ".ts", ".tsx", ".js", ".jsx", ".java", ".rs", ".rb", ".php":
		return true
	}
	return false
}
