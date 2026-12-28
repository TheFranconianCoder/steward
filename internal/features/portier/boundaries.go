package portier

import "context"

// CommandResult is the captured output of one Portier command.
type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// RuntimeStatus is the parsed output of `portier status --json`.
type RuntimeStatus struct {
	Version string
	Apps    []StatusApp
}

// Paths are the file locations exposed in the Portier status view.
type Paths struct {
	ConfigPath string
	AppsDir    string
}

// ConfigRepository is the outgoing boundary for Portier config and manifests.
type ConfigRepository interface {
	Paths() Paths
	LoadConfig() Config
	SaveConfig(Config) (Config, error)
	ListApps() ([]App, error)
	SaveApp(App) (App, error)
	DeleteApp(path string) error
}

// CLI is the outgoing boundary implemented by the Portier CLI gateway.
type CLI interface {
	FindBinary(ctx context.Context) string
	Version(ctx context.Context) (string, error)
	Status(ctx context.Context) (RuntimeStatus, error)
	RegisterManifest(ctx context.Context, manifestPath string) (string, error)
	RegisterApp(ctx context.Context, app App) (string, error)
	Control(ctx context.Context, action, name string) (string, error)
	Restart(ctx context.Context) (CommandResult, error)
}

// ToolResolver is the outgoing boundary to mise-backed tool installation and
// lookup, implemented by the mise-for-portier feature gateway.
type ToolResolver interface {
	Installed() bool
	Binary() string
	Which(ctx context.Context, tool string) (string, error)
	UseGlobal(ctx context.Context, spec string) (CommandResult, error)
}

// Browser is the outgoing boundary for opening an app URL.
type Browser interface {
	Open(rawURL string) error
}

// CommandExecutor runs external commands for native Portier tool installers.
type CommandExecutor interface {
	Run(ctx context.Context, dir, name string, args ...string) (CommandResult, error)
}

// Host exposes user-environment facts needed to run tool installers.
type Host interface {
	HomeDir() string
}

// RegisterToolResult is returned when a mise tool is registered in Portier.
type RegisterToolResult struct {
	Success bool
	Error   string
	Output  string
	App     *App
}

// Dependencies are the outgoing boundaries wired into Portier use cases.
type Dependencies struct {
	Repository ConfigRepository
	CLI        CLI
	Tools      ToolResolver
	Browser    Browser
	Commands   CommandExecutor
	Host       Host
}
