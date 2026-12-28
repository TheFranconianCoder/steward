package environment

import "context"

// CommandResult is the captured output of the mise installer command.
type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Mise is the outgoing boundary for mise installation and version facts.
type Mise interface {
	Installed() bool
	Version(ctx context.Context) (string, error)
	InstallURL() string
	Install(ctx context.Context) (CommandResult, error)
}

// Portier is the outgoing boundary for Portier runtime facts.
type Portier interface {
	RuntimeInfo(ctx context.Context) (binary, version string)
}

// Updates is the outgoing boundary for the self-update release verification.
type Updates interface {
	ReleaseVerified() bool
}

// Host exposes process and user-environment facts.
type Host interface {
	ExecutablePath() string
	ConfigPath() string
	ConfigExists() bool
	TrayManaged() bool
	OS() string
	Arch() string
}

// Dependencies are the outgoing boundaries wired into environment use cases.
type Dependencies struct {
	Mise    Mise
	Portier Portier
	Updates Updates
	Host    Host
	Version string
}
