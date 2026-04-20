package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// MCPConfig is the .mcp.json schema supported by Claude Code, Cursor, Antigravity.
type MCPConfig struct {
	McpServers map[string]MCPServer `json:"mcpServers"`
}

type MCPServer struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Env     MCPEnv   `json:"env"`
}

type MCPEnv struct{}

// Install writes the .mcp.json config file in the current directory.
func Install() error {
	binary, err := resolveServerCommand()
	if err != nil {
		return err
	}

	config := MCPConfig{
		McpServers: map[string]MCPServer{
			"codegraph": {
				Command: binary,
				Args:    []string{"serve"},
				Env:     MCPEnv{},
			},
		},
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	path := ".mcp.json"
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}

	absPath, _ := filepath.Abs(path)
	fmt.Printf("✓ Created %s\n", absPath)
	fmt.Println()
	fmt.Println("Configured server:")
	fmt.Printf("  command: %s\n", binary)
	fmt.Printf("  args:    serve\n")
	fmt.Println()
	fmt.Println("Restart your AI IDE to pick up the new MCP server.")
	fmt.Println("Supported: Cursor, Claude Code, Antigravity, Windsurf, Zed, Continue")

	return nil
}

// resolveServerCommand finds the best binary to use in the config.
func resolveServerCommand() (string, error) {
	// 1. If running as a built binary already in PATH, use that
	if exe, err := os.Executable(); err == nil {
		if !strings.Contains(exe, "go-build") && !strings.Contains(exe, "tmp") {
			abs, _ := filepath.Abs(exe)
			return abs, nil
		}
	}

	// 2. Look for 'codegraph' in the local directory
	local := "./codegraph"
	if _, err := os.Stat(local); err == nil {
		abs, _ := filepath.Abs(local)
		return abs, nil
	}

	// 3. Look for it in PATH
	if path, err := exec.LookPath("codegraph"); err == nil {
		return path, nil
	}

	// 4. Fall back to 'go run .'
	return "go", nil
}
