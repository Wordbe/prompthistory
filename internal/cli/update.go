package cli

import (
	"fmt"
	"runtime"

	"github.com/anthropics/prompthistory/internal/updater"
	"github.com/spf13/cobra"
)

var updateForce bool

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update prompthistory to the latest version",
		Long: `Check for and install the latest version of prompthistory.

Downloads the latest release from GitHub and replaces the current binary.

Examples:
  prompthistory update           # Update to latest version
  prompthistory update --force   # Force update even if already up to date`,
		RunE: runUpdate,
	}

	cmd.Flags().BoolVar(&updateForce, "force", false, "Force update even if already up to date")

	return cmd
}

func runUpdate(cmd *cobra.Command, args []string) error {
	currentVersion := Version
	fmt.Printf("Current version: %s\n", currentVersion)

	if currentVersion == "dev" {
		fmt.Println()
		fmt.Println("Warning: Running a development build.")
		fmt.Println("Self-update works best with release builds.")
		fmt.Println("You can also update manually: go install github.com/anthropics/prompthistory/cmd/prompthistory@latest")
		if !updateForce {
			fmt.Println()
			fmt.Println("Use --force to update anyway.")
			return nil
		}
		fmt.Println()
	}

	fmt.Println("Checking for updates...")

	release, err := updater.FetchLatestRelease()
	if err != nil {
		return fmt.Errorf("failed to check for updates: %w", err)
	}

	latestVersion := release.TagName
	cmp := updater.CompareVersions(currentVersion, latestVersion)

	if cmp == 0 && !updateForce {
		fmt.Printf("Already up to date! (%s)\n", latestVersion)
		return nil
	}
	if cmp < 0 && !updateForce {
		fmt.Printf("Current version (%s) is newer than latest release (%s)\n", currentVersion, latestVersion)
		return nil
	}

	if cmp > 0 {
		fmt.Printf("New version available: %s -> %s\n", currentVersion, latestVersion)
	} else {
		fmt.Printf("Reinstalling version %s\n", latestVersion)
	}

	// Find platform-specific asset
	asset := updater.FindAsset(release)
	if asset == nil {
		return fmt.Errorf("no binary found for %s/%s in release %s\nYou can update manually: go install github.com/anthropics/prompthistory/cmd/prompthistory@latest",
			runtime.GOOS, runtime.GOARCH, latestVersion)
	}

	// Download with progress
	fmt.Printf("Downloading %s...\n", asset.Name)
	data, err := updater.DownloadAsset(asset, func(downloaded, total int64) {
		if total > 0 {
			pct := float64(downloaded) / float64(total) * 100
			fmt.Printf("\r  %.0f%% (%d / %d bytes)", pct, downloaded, total)
		}
	})
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	fmt.Println()

	// Replace binary
	fmt.Println("Installing...")
	if err := updater.ReplaceBinary(data); err != nil {
		return fmt.Errorf("update failed: %w", err)
	}

	fmt.Printf("Successfully updated to %s!\n", latestVersion)
	return nil
}
