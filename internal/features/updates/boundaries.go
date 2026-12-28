package updates

import (
	"context"
	"time"
)

// StateRepository is the outgoing boundary that persists cached update state.
type StateRepository interface {
	Load() State
	Save(State) error
}

// ToolUpdateSource is the outgoing boundary to mise's outdated tool listing,
// implemented by the mise-for-updates feature gateway.
type ToolUpdateSource interface {
	Installed() bool
	OutdatedGlobal(ctx context.Context, fresh bool) ([]Outdated, error)
}

// ReleaseInfo is the latest Steward release reported by a release checker.
type ReleaseInfo struct {
	Version     string
	Notes       string
	ReleaseURL  string
	AssetName   string
	PublishedAt time.Time
}

// ReleaseChecker is the outgoing boundary to the GitHub release provider.
type ReleaseChecker interface {
	Check(ctx context.Context, currentVersion string) (*ReleaseInfo, error)
}

// VersionVerifier checks whether a Steward version has a published release tag.
type VersionVerifier interface {
	VersionExists(ctx context.Context, version string) bool
}

// SelfRelease describes an available Steward release.
type SelfRelease struct {
	Version string
}

// SelfInstaller drives the native updater for Steward itself.
type SelfInstaller interface {
	Check(ctx context.Context) (*SelfRelease, error)
	DownloadAndInstall(ctx context.Context) error
	Restart(ctx context.Context) error
}

// ReopenMarker persists the GUI reopen request across a self-update restart.
type ReopenMarker interface {
	Write() error
	Clear()
}

// SelfUpdateNotifier reports self-update lifecycle events.
type SelfUpdateNotifier interface {
	UpdaterRestarting()
	UpdaterRestartFailed()
}

// TrayEnvironment exposes whether this GUI process is owned by the tray.
type TrayEnvironment interface {
	TrayManaged() bool
}

// SelfUpdateResult is returned by InstallSelfUpdate.
type SelfUpdateResult struct {
	Success          bool
	Output           string
	Error            string
	Warnings         []string
	RestartScheduled bool
}

// Dependencies are the outgoing boundaries wired into updates use cases.
type Dependencies struct {
	Tools         ToolUpdateSource
	Releases      ReleaseChecker
	Versions      VersionVerifier
	States        StateRepository
	Version       string
	SelfInstaller SelfInstaller
	ReopenMarker  ReopenMarker
	Notifier      SelfUpdateNotifier
	Host          TrayEnvironment
}
