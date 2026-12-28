// Package github adapts GitHub Releases metadata for Steward's updater.
package github

import (
	"context"
	"runtime"
	"strings"

	"github.com/TheFranconianCoder/steward/internal/features/updates"
	wailsupdater "github.com/wailsapp/wails/v3/pkg/updater"
	wailsgithub "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

const (
	// Repo is the GitHub repository that publishes Steward releases.
	Repo = "TheFranconianCoder/steward"
	// ReleasesAPI is the latest-release endpoint.
	ReleasesAPI = "https://api.github.com/repos/" + Repo + "/releases/latest"
	// ChecksumAsset is the checksum sidecar published beside release assets.
	ChecksumAsset = "SHA256SUMS"
)

// Platform returns the Wails updater platform/arch keys for release assets.
// macOS ships one universal .app archive, so both architectures map to
// darwin/universal.
func Platform() (platform, arch string) {
	if runtime.GOOS == "darwin" {
		return "darwin", "universal"
	}

	return runtime.GOOS, runtime.GOARCH
}

// NewProvider builds the GitHub Releases provider used by the Wails updater.
func NewProvider(token string) (*wailsgithub.Provider, error) {
	return wailsgithub.New(wailsgithub.Config{
		Repository:    Repo,
		Token:         strings.TrimSpace(token),
		ChecksumAsset: ChecksumAsset,
	})
}

// ReleaseChecker adapts the GitHub provider to the updates feature boundary.
type ReleaseChecker struct {
	Provider *wailsgithub.Provider
	Platform func() (string, string)
}

// NewReleaseChecker creates a release checker around a GitHub provider.
func NewReleaseChecker(provider *wailsgithub.Provider) *ReleaseChecker {
	return &ReleaseChecker{Provider: provider, Platform: Platform}
}

// Check queries the latest release for the current platform.
func (c *ReleaseChecker) Check(ctx context.Context, currentVersion string) (*updates.ReleaseInfo, error) {
	if c.Provider == nil {
		return nil, nil
	}
	platform, arch := Platform()
	if c.Platform != nil {
		platform, arch = c.Platform()
	}
	release, err := c.Provider.Check(ctx, wailsupdater.CheckRequest{
		CurrentVersion: currentVersion,
		Platform:       platform,
		Arch:           arch,
	})
	if err != nil {
		return nil, err
	}
	if release == nil {
		return nil, nil
	}
	info := &updates.ReleaseInfo{
		Version:     release.Version,
		Notes:       release.Notes,
		AssetName:   release.Artifact.Filename,
		PublishedAt: release.PublishedAt,
	}
	if release.Metadata != nil {
		if releaseURL, ok := release.Metadata["github.release.htmlURL"].(string); ok {
			info.ReleaseURL = releaseURL
		}
	}

	return info, nil
}
