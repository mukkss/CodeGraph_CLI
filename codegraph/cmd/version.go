package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/updater"
	"github.com/spf13/cobra"
)

// Version is the current version of CodeGraph CLI.
// It is overwritten by GoReleaser during the build process.
var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show build version and update the CLI",
	RunE: func(cmd *cobra.Command, args []string) error {
		update, _ := cmd.Flags().GetBool("update")
		if !update {
			fmt.Printf("CodeGraph CLI %s\n", Version)
			return nil
		}

		// Self-update logic
		fmt.Println("Checking for updates...")
		fmt.Printf("Current version: %s\n", Version)

		release, err := updater.CheckLatestRelease()
		if err != nil {
			return fmt.Errorf("update check failed: %w", err)
		}

		latest := release.TagName
		fmt.Printf("Latest version:  %s\n", latest)

		if !updater.IsNewer(Version, latest) {
			fmt.Println("\nCodeGraph CLI is already up to date.")
			return nil
		}

		goos, goarch := updater.CurrentPlatform()
		assetName, err := updater.ExpectedAssetName(latest, goos, goarch)
		if err != nil {
			return err
		}

		asset, checksumAsset, err := updater.FindAsset(release, assetName)
		if err != nil {
			return err
		}

		fmt.Printf("\nDownloading %s...\n", assetName)
		archivePath, err := updater.DownloadToTemp(asset.BrowserDownloadURL, assetName)
		if err != nil {
			return err
		}
		defer os.Remove(archivePath)

		if checksumAsset != nil {
			fmt.Println("Verifying checksum...")
			if err := updater.VerifyChecksum(archivePath, checksumAsset.BrowserDownloadURL, assetName); err != nil {
				return fmt.Errorf("checksum verification failed: %w", err)
			}
		}

		binaryPath, err := updater.ExtractBinary(archivePath, goos)
		if err != nil {
			return fmt.Errorf("failed to extract binary: %w", err)
		}
		defer os.RemoveAll(filepath.Dir(binaryPath))

		fmt.Println("Installing...")
		if err := updater.ReplaceExecutable(binaryPath); err != nil {
			return err
		}

		fmt.Printf("\n✓ Updated successfully to %s\n", latest)
		return nil
	},
}

func init() {
	versionCmd.Flags().Bool("update", false, "Check for and install the latest release")
	rootCmd.AddCommand(versionCmd)
}