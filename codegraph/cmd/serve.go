package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/logger"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/mcp"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/watch"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server for AI IDE integration",
	Long: `Starts the CodeGraph MCP (Model Context Protocol) server over stdio.
If --watch is provided, it also monitors the repository for file changes
and automatically updates the graph in the background.

The server stops when stdin closes. SIGINT and SIGTERM use their default
behavior and terminate the process, which also stops the watcher.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		watchFlag, _ := cmd.Flags().GetBool("watch")
		if !watchFlag {
			return mcp.Serve()
		}

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			defer close(done)
			if err := runWatcher(ctx); err != nil {
				logger.Log.Error().Err(err).Msg("watcher failed")
			}
		}()

		err := mcp.Serve()
		// Stop the watcher and wait for any in-flight rebuild to finish.
		cancel()
		<-done
		return err
	},
}

func init() {
	serveCmd.Flags().Bool("watch", false, "Auto-update the graph on file changes in the background")
	rootCmd.AddCommand(serveCmd)
}

// runWatcher watches the project root (the working directory, which is also
// the directory `build` scans) and rebuilds the graph by invoking `build`.
func runWatcher(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ignored := map[string]bool{}
	for _, item := range cfg.Ignore {
		ignored[item] = true
	}

	root, err := os.Getwd()
	if err != nil {
		return err
	}

	return watch.Run(ctx, watch.Config{
		Root:       root,
		Ignore:     ignored,
		Extensions: watch.ExtensionsFor(cfg.Languages),
		Rebuild:    rebuildGraph,
		Report: func(err error) {
			if err != nil {
				logger.Log.Error().Err(err).Msg("background graph update failed")
				return
			}
			logger.Log.Info().Msg("background graph update complete")
		},
	})
}

// rebuildGraph runs `codegraph build` as a subprocess and includes its stderr in any error.
func rebuildGraph(ctx context.Context) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd := exec.Command(exe, "build") // not context-bound: an in-flight build is allowed to finish on shutdown, never SIGKILLed mid-write
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("build failed: %w: %s", err, msg)
		}
		return fmt.Errorf("build failed: %w", err)
	}
	return nil
}
