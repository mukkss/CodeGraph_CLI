// Package updater handles self-update logic for CodeGraph CLI.
// It fetches the latest release from GitHub, downloads the correct
// platform-specific archive, verifies its checksum, and atomically
// replaces the running binary.
package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	githubOwner = "mukkss"
	githubRepo  = "CodeGraph_CLI"
	binaryName  = "codegraph"
	httpTimeout = 15 * time.Second
	dlTimeout   = 10 * time.Minute
)

// Release is a GitHub release payload (subset of the API response).
type Release struct {
	TagName string  `json:"tag_name"`
	Assets  []Asset `json:"assets"`
}

// Asset is a single downloadable file attached to a release.
type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

// CheckLatestRelease returns the latest GitHub Release for this project.
func CheckLatestRelease() (*Release, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", githubOwner, githubRepo)

	client := &http.Client{Timeout: httpTimeout}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "codegraph-cli-selfupdate")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot reach GitHub API (check internet connection): %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// continue below
	case http.StatusForbidden:
		return nil, fmt.Errorf("GitHub API rate limit exceeded — try again later")
	case http.StatusNotFound:
		return nil, fmt.Errorf("no releases found for %s/%s", githubOwner, githubRepo)
	default:
		return nil, fmt.Errorf("GitHub API returned unexpected status %d", resp.StatusCode)
	}

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("failed to parse GitHub API response: %w", err)
	}

	return &release, nil
}

// CurrentPlatform returns the runtime OS and arch in goreleaser naming convention.
func CurrentPlatform() (goos, goarch string) {
	return runtime.GOOS, runtime.GOARCH
}

// ExpectedAssetName returns the goreleaser-formatted archive filename for the
// given version and platform (e.g. "codegraph_0.1.1_linux_amd64.tar.gz").
func ExpectedAssetName(version, goos, goarch string) (string, error) {
	ver := strings.TrimPrefix(version, "v")

	switch goos {
	case "linux", "darwin":
		// OK
	case "windows":
		// OK
	default:
		return "", fmt.Errorf("unsupported OS %q — please update manually from https://github.com/%s/%s/releases", goos, githubOwner, githubRepo)
	}

	switch goarch {
	case "amd64", "arm64":
		// OK
	default:
		return "", fmt.Errorf("unsupported architecture %q — please update manually", goarch)
	}

	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}

	return fmt.Sprintf("%s_%s_%s_%s%s", binaryName, ver, goos, goarch, ext), nil
}

// FindAsset locates the download asset and optional checksum asset in the release.
func FindAsset(release *Release, assetName string) (target *Asset, checksums *Asset, err error) {
	for i := range release.Assets {
		a := &release.Assets[i]
		switch a.Name {
		case assetName:
			target = a
		case "checksums.txt":
			checksums = a
		}
	}

	if target == nil {
		return nil, nil, fmt.Errorf("asset %q not found in release %s\n\nAvailable assets:\n%s",
			assetName, release.TagName, listAssets(release))
	}

	return target, checksums, nil
}

func listAssets(r *Release) string {
	var sb strings.Builder
	for _, a := range r.Assets {
		sb.WriteString("  - " + a.Name + "\n")
	}
	return sb.String()
}

// DownloadToTemp downloads url into a temporary file and returns its path.
// The caller is responsible for removing the file.
func DownloadToTemp(url, suggestedName string) (string, error) {
	client := &http.Client{Timeout: dlTimeout}

	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	tmp, err := os.CreateTemp("", "codegraph-update-*-"+suggestedName)
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", fmt.Errorf("failed to write download: %w", err)
	}

	tmp.Close()
	return tmp.Name(), nil
}

// VerifyChecksum downloads checksums.txt from checksumURL and verifies the
// SHA-256 hash of archivePath against the entry for assetName.
func VerifyChecksum(archivePath, checksumURL, assetName string) error {
	client := &http.Client{Timeout: httpTimeout}

	resp, err := client.Get(checksumURL)
	if err != nil {
		return fmt.Errorf("failed to download checksums: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read checksums: %w", err)
	}

	expected := ""
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == assetName {
			expected = fields[0]
			break
		}
	}

	if expected == "" {
		return fmt.Errorf("no checksum entry for %q in checksums.txt", assetName)
	}

	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open archive for hashing: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("failed to hash archive: %w", err)
	}

	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expected {
		return fmt.Errorf("checksum mismatch:\n  expected: %s\n  actual:   %s", expected, actual)
	}

	return nil
}

// ExtractBinary extracts the binary from the archive into a temp directory.
// Returns the full path to the extracted binary. The caller should
// defer os.RemoveAll(filepath.Dir(path)) to clean up.
func ExtractBinary(archivePath, goos string) (string, error) {
	tmpDir, err := os.MkdirTemp("", "codegraph-extract-*")
	if err != nil {
		return "", fmt.Errorf("failed to create extraction directory: %w", err)
	}

	if goos == "windows" {
		return extractZip(archivePath, tmpDir)
	}
	return extractTarGz(archivePath, tmpDir)
}

func extractTarGz(archivePath, destDir string) (string, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return "", fmt.Errorf("failed to open archive: %w", err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return "", fmt.Errorf("failed to decompress gzip: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("failed to read tar entry: %w", err)
		}

		if filepath.Base(hdr.Name) != binaryName {
			continue
		}

		destPath := filepath.Join(destDir, binaryName)
		out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			return "", fmt.Errorf("failed to create binary file: %w", err)
		}

		if _, err := io.Copy(out, tr); err != nil {
			out.Close()
			return "", fmt.Errorf("failed to write binary: %w", err)
		}

		out.Close()
		return destPath, nil
	}

	return "", fmt.Errorf("binary %q not found in archive", binaryName)
}

func extractZip(archivePath, destDir string) (string, error) {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", fmt.Errorf("failed to open zip: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		base := filepath.Base(f.Name)
		// Accept both "codegraph" and "codegraph.exe"
		if base != binaryName && base != binaryName+".exe" {
			continue
		}

		destPath := filepath.Join(destDir, base)
		out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			return "", fmt.Errorf("failed to create binary file: %w", err)
		}

		rc, err := f.Open()
		if err != nil {
			out.Close()
			return "", fmt.Errorf("failed to open zip entry: %w", err)
		}

		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return "", fmt.Errorf("failed to write binary: %w", err)
		}

		return destPath, nil
	}

	return "", fmt.Errorf("binary not found in zip archive")
}

// ReplaceExecutable atomically replaces the currently running binary
// with newBinaryPath. A backup is created first; if the copy fails,
// the backup is restored automatically.
func ReplaceExecutable(newBinaryPath string) error {
	currentExe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot locate current executable: %w", err)
	}

	// Resolve symlinks to get the real path on disk.
	currentExe, err = filepath.EvalSymlinks(currentExe)
	if err != nil {
		return fmt.Errorf("cannot resolve executable path: %w", err)
	}

	// Preserve current permissions.
	info, err := os.Stat(currentExe)
	if err != nil {
		return fmt.Errorf("cannot stat current executable: %w", err)
	}

	backupPath := currentExe + ".old"

	// On Unix, rename is atomic on the same filesystem.
	// On Windows, rename works but requires the file not be locked.
	if err := os.Rename(currentExe, backupPath); err != nil {
		return fmt.Errorf("cannot move current binary (permission denied?): %w", err)
	}

	if err := copyFile(newBinaryPath, currentExe, info.Mode()); err != nil {
		// Rollback: restore the old binary.
		if rbErr := os.Rename(backupPath, currentExe); rbErr != nil {
			return fmt.Errorf("install failed AND rollback failed — restore manually from %s: original error: %w", backupPath, err)
		}
		return fmt.Errorf("install failed (old binary restored): %w", err)
	}

	_ = os.Remove(backupPath)
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("cannot open source binary: %w", err)
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return fmt.Errorf("cannot create destination binary: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("failed to copy binary: %w", err)
	}

	return nil
}

// ── Version comparison ─────────────────────────────────────────────────────

// IsNewer returns true if latest is strictly greater than current,
// using simple major.minor.patch comparison.
func IsNewer(current, latest string) bool {
	c := parseSemver(current)
	l := parseSemver(latest)
	return compareSemver(c, l) < 0
}

type semver struct{ major, minor, patch int }

func parseSemver(v string) semver {
	v = strings.TrimPrefix(v, "v")
	parts := strings.SplitN(v, ".", 3)
	sv := semver{}
	if len(parts) > 0 {
		fmt.Sscanf(parts[0], "%d", &sv.major)
	}
	if len(parts) > 1 {
		fmt.Sscanf(parts[1], "%d", &sv.minor)
	}
	if len(parts) > 2 {
		fmt.Sscanf(parts[2], "%d", &sv.patch)
	}
	return sv
}

func compareSemver(a, b semver) int {
	if a.major != b.major {
		return a.major - b.major
	}
	if a.minor != b.minor {
		return a.minor - b.minor
	}
	return a.patch - b.patch
}
