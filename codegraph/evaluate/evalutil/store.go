package evalutil

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// SetupStore prepares the environment for a specific repository evaluation.
// it resets the store singleton and initializes the DB at the given path.
// It returns the DB path and a function to restore the original working directory.
func SetupStore(repoPath string) (string, func(), error) {
	oldWd, _ := os.Getwd()
	if err := os.Chdir(repoPath); err != nil {
		return "", nil, err
	}

	restore := func() {
		os.Chdir(oldWd)
	}

	// 1. Reset singleton to clear state from previous runs
	store.Reset()

	dotDir := ".codegraph"
	dbPath := filepath.Join(dotDir, "graph.db")

	// 2. Clear existing DB
	os.RemoveAll(dotDir)
	if err := os.MkdirAll(dotDir, 0755); err != nil {
		return "", restore, err
	}

	// 3. Initialize schema
	if err := store.InitDB(dbPath); err != nil {
		return "", restore, err
	}

	// 4. Create a dummy config so store.DB() finds the correct path
	configContent := fmt.Sprintf("db_path: %s\n", dbPath)
	if err := os.WriteFile(filepath.Join(dotDir, "config.yaml"), []byte(configContent), 0644); err != nil {
		return "", restore, err
	}

	return dbPath, restore, nil
}
