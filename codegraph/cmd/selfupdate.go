package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/updater"
	"github.com/spf13/cobra"
)

var selfUpdateCmd = &cobra.Command{
	Use:   "self-update",
	Short: "Update codegraph to the latest release from GitHub",
	Long: `Checks GitHub for a newer release, downloads the correct binary for your
platform, verifies its checksum, and replaces the running binary atomically.

The old binary is preserved as a backup during installation. If anything fails,
it is automatically restored.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Checking for updates...")
		fmt.Printf("Current version: %s\n", Version)

		// 1. Fetch latest release metadata
		release, err := updater.CheckLatestRelease()
		if err != nil {
			return fmt.Errorf("update check failed: %w", err)
		}

		latest := release.TagName
		fmt.Printf("Latest version:  %s\n", latest)

		// 2. Already up to date?
		if !updater.IsNewer(Version, latest) {
			fmt.Println("\nCodeGraph CLI is already up to date.")
			return nil
		}

		// 3. Resolve platform
		goos, goarch := updater.CurrentPlatform()
		assetName, err := updater.ExpectedAssetName(latest, goos, goarch)
		if err != nil {
			return err
		}

		// 4. Locate asset in release
		asset, checksumAsset, err := updater.FindAsset(release, assetName)
		if err != nil {
			return err
		}

		// 5. Download archive
		fmt.Printf("\nDownloading %s...\n", assetName)
		archivePath, err := updater.DownloadToTemp(asset.BrowserDownloadURL, assetName)
		if err != nil {
			return err
		}
		defer os.Remove(archivePath)

		// 6. Verify checksum (skipped gracefully if checksums.txt absent)
		if checksumAsset != nil {
			fmt.Println("Verifying checksum...")
			if err := updater.VerifyChecksum(archivePath, checksumAsset.BrowserDownloadURL, assetName); err != nil {
				return fmt.Errorf("checksum verification failed: %w", err)
			}
		} else {
			fmt.Println("(checksums.txt not found in release, skipping verification)")
		}

		// 7. Extract binary from archive
		binaryPath, err := updater.ExtractBinary(archivePath, goos)
		if err != nil {
			return fmt.Errorf("failed to extract binary: %w", err)
		}
		defer os.RemoveAll(filepath.Dir(binaryPath))

		// 8. Install
		fmt.Println("Installing...")
		if err := updater.ReplaceExecutable(binaryPath); err != nil {
			return err
		}

		fmt.Printf("\n✓ Updated successfully to %s\n", latest)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(selfUpdateCmd)
}
