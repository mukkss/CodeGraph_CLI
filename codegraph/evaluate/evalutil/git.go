package evalutil

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// PrepareRepo clones a repository if it doesn't exist, or fetches updates if it does.
// It then checks out the specified commit/ref.
func PrepareRepo(reposDir, name, url, commit string) (string, error) {
	repoPath := filepath.Join(reposDir, name)

	if _, err := os.Stat(repoPath); os.IsNotExist(err) {
		// Clone
		cmd := exec.Command("git", "clone", "--depth", "50", url, repoPath)
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("failed to clone %s: %v\nOutput: %s", url, err, string(out))
		}
	} else {
		// Fetch
		cmd := exec.Command("git", "fetch", "--all")
		cmd.Dir = repoPath
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("failed to fetch updates for %s: %v\nOutput: %s", name, err, string(out))
		}
	}

	// Checkout
	if commit == "" {
		commit = "HEAD"
	}
	cmd := exec.Command("git", "checkout", commit)
	cmd.Dir = repoPath
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("failed to checkout %s in %s: %v\nOutput: %s", commit, name, err, string(out))
	}

	return repoPath, nil
}
