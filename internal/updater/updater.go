// Package updater provides self-update functionality for prompthistory.
// It fetches the latest release from GitHub and replaces the current binary.
package updater

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	repoOwner = "anthropics"
	repoName  = "prompthistory"
	apiURL    = "https://api.github.com/repos/" + repoOwner + "/" + repoName + "/releases/latest"
)

// Release represents a GitHub release.
type Release struct {
	TagName string  `json:"tag_name"`
	Name    string  `json:"name"`
	Assets  []Asset `json:"assets"`
	HTMLURL string  `json:"html_url"`
}

// Asset represents a release asset (binary file).
type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

// FetchLatestRelease fetches the latest release info from GitHub.
func FetchLatestRelease() (*Release, error) {
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "prompthistory-updater")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("no releases found")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("parsing release: %w", err)
	}

	return &release, nil
}

// CompareVersions compares two version strings.
// Returns:
//
//	1  if current < latest (update available)
//	0  if current == latest
//	-1 if current > latest
func CompareVersions(current, latest string) int {
	current = strings.TrimPrefix(current, "v")
	latest = strings.TrimPrefix(latest, "v")

	// "dev" is always considered older
	if current == "dev" || current == "" {
		return 1
	}
	if latest == "dev" || latest == "" {
		return -1
	}

	// Strip any suffix after hyphen (e.g., "1.0.0-dirty" -> "1.0.0")
	current = strings.SplitN(current, "-", 2)[0]
	latest = strings.SplitN(latest, "-", 2)[0]

	currentParts := strings.Split(current, ".")
	latestParts := strings.Split(latest, ".")

	// Pad to same length
	for len(currentParts) < 3 {
		currentParts = append(currentParts, "0")
	}
	for len(latestParts) < 3 {
		latestParts = append(latestParts, "0")
	}

	for i := 0; i < 3; i++ {
		c, _ := strconv.Atoi(currentParts[i])
		l, _ := strconv.Atoi(latestParts[i])
		if c < l {
			return 1
		}
		if c > l {
			return -1
		}
	}

	return 0
}

// AssetName returns the expected binary asset name for the current platform.
func AssetName() string {
	return fmt.Sprintf("prompthistory-%s-%s", runtime.GOOS, runtime.GOARCH)
}

// FindAsset finds the matching asset for the current platform in a release.
func FindAsset(release *Release) *Asset {
	name := AssetName()
	for i := range release.Assets {
		if release.Assets[i].Name == name {
			return &release.Assets[i]
		}
	}
	return nil
}

// ProgressFunc is called during download with bytes downloaded and total size.
type ProgressFunc func(downloaded, total int64)

// DownloadAsset downloads a release asset binary.
func DownloadAsset(asset *Asset, progressFn ProgressFunc) ([]byte, error) {
	resp, err := http.Get(asset.BrowserDownloadURL)
	if err != nil {
		return nil, fmt.Errorf("downloading asset: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	total := resp.ContentLength
	if total <= 0 {
		total = asset.Size
	}

	var downloaded int64
	buf := make([]byte, 0, total)
	tmp := make([]byte, 32*1024)

	for {
		n, err := resp.Body.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			downloaded += int64(n)
			if progressFn != nil {
				progressFn(downloaded, total)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading download: %w", err)
		}
	}

	return buf, nil
}

// ReplaceBinary atomically replaces the current binary with new data.
func ReplaceBinary(data []byte) error {
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("finding executable path: %w", err)
	}

	// Resolve symlinks to get the actual binary path
	execPath, err = filepath.EvalSymlinks(execPath)
	if err != nil {
		return fmt.Errorf("resolving symlinks: %w", err)
	}

	dir := filepath.Dir(execPath)

	// Write new binary to a temp file in the same directory (same filesystem for atomic rename)
	tmpFile, err := os.CreateTemp(dir, "prompthistory-update-*")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmpPath := tmpFile.Name()

	// Clean up temp file on any error
	defer func() {
		if tmpPath != "" {
			os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return fmt.Errorf("writing new binary: %w", err)
	}
	if err := tmpFile.Chmod(0755); err != nil {
		tmpFile.Close()
		return fmt.Errorf("setting permissions: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	// Backup current binary
	oldPath := execPath + ".old"
	if err := os.Rename(execPath, oldPath); err != nil {
		return fmt.Errorf("backing up current binary: %w", err)
	}

	// Atomic rename: new -> current
	if err := os.Rename(tmpPath, execPath); err != nil {
		// Rollback: restore backup
		if rbErr := os.Rename(oldPath, execPath); rbErr != nil {
			return fmt.Errorf("CRITICAL: failed to install new binary (%v) AND failed to rollback (%v)", err, rbErr)
		}
		return fmt.Errorf("installing new binary (rolled back): %w", err)
	}

	// Temp file is now the real binary, don't clean it up
	tmpPath = ""

	// Clean up backup (best effort)
	os.Remove(oldPath)

	return nil
}
