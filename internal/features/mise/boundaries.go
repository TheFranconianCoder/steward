package mise

import (
	"context"
	"time"
)

// CommandResult is the captured output of one mise command.
type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// SelfStatus describes the running Steward binary and its update state.
type SelfStatus struct {
	ReleaseVerified bool
	Current         string
	Available       bool
	Version         string
	ReleaseURL      string
	Notes           string
	PublishedAt     string
	AssetName       string
	LastCheck       time.Time
	LastError       string
}

// UpdateState is the periodic update state consumed by package workflows.
type UpdateState struct {
	LastCheck time.Time
	Outdated  []Outdated
	Self      SelfStatus
	LastError string
}

// PortierRuntime is the Portier daemon runtime status subset needed here.
type PortierRuntime struct {
	Installed     bool
	DaemonRunning bool
}

// PortierApp is the Portier app reference needed by package workflows.
type PortierApp struct {
	Name     string
	Runner   string
	MiseTool string
	Path     string
}

// PackageTool is one row in the package manager.
type PackageTool struct {
	Name              string
	Requested         string
	Current           string
	Latest            string
	Bump              string
	Installed         bool
	Active            bool
	HasUpdate         bool
	InstalledVersions []string
	Source            string
	PortierManaged    bool
	PortierApps       []string
}

// PackageSnapshot is the complete package manager view.
type PackageSnapshot struct {
	MiseInstalled bool
	MiseVersion   string
	Tools         []PackageTool
	Outdated      []Outdated
	UpdateCount   int
	CheckedAt     time.Time
	LastError     string
	Self          SelfStatus
}

// UpdateResult is returned by package update operations.
type UpdateResult struct {
	Success  bool
	Output   string
	Error    string
	Warnings []string
	Snapshot PackageSnapshot
}

// CLI is the outgoing boundary implemented by the mise CLI gateway.
type CLI interface {
	FindBinary() string
	Version(ctx context.Context) (string, error)
	Install(ctx context.Context) (CommandResult, error)
	ListGlobal(ctx context.Context) (map[string][]ToolRecord, error)
	ListInstalledAll(ctx context.Context) (map[string][]ToolRecord, error)
	OutdatedGlobal(ctx context.Context) ([]Outdated, error)
	Upgrade(ctx context.Context, tool string) (CommandResult, error)
	UseGlobal(ctx context.Context, spec string) (CommandResult, error)
	Which(ctx context.Context, tool string) (string, error)
}

// Updates is the outgoing boundary for cached and fresh update state.
type Updates interface {
	LoadState() UpdateState
	CheckTools(ctx context.Context) UpdateState
}

// Portier is the outgoing boundary for Portier app lookup and re-registration.
type Portier interface {
	Status(ctx context.Context) PortierRuntime
	ListApps(ctx context.Context) ([]PortierApp, error)
	RegisterManifest(ctx context.Context, manifestPath string) (string, error)
}

// Notifier reports update state changes to the tray supervisor.
type Notifier interface {
	UpdatesAvailable(count int)
}

// Dependencies are the outgoing boundaries wired into mise use cases.
type Dependencies struct {
	CLI      CLI
	Updates  Updates
	Portier  Portier
	Notifier Notifier
	Version  string
}
