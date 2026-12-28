// Package system adapts OS and framework facilities to use-case ports.
package system

import (
	"os"
	"runtime"

	"github.com/TheFranconianCoder/steward/internal/infrastructure/paths"
)

// Environment exposes runtime and user-environment facts to feature use cases.
type Environment struct {
	trayManaged bool
}

// NewEnvironment captures process environment facts at startup.
func NewEnvironment() Environment {
	return Environment{trayManaged: os.Getenv("STEWARD_TRAY") == "1"}
}

// ExecutablePath returns the current process executable path.
func (Environment) ExecutablePath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}

	return exe
}

// ConfigPath returns Steward's config.toml path.
func (Environment) ConfigPath() string { return paths.ConfigFile() }

// ConfigExists reports whether Steward's config.toml exists.
func (Environment) ConfigExists() bool {
	_, err := os.Stat(paths.ConfigFile())

	return err == nil
}

// TrayManaged reports whether this GUI process is owned by the tray supervisor.
func (e Environment) TrayManaged() bool { return e.trayManaged }

// OS returns the runtime operating system.
func (Environment) OS() string { return runtime.GOOS }

// Arch returns the runtime architecture.
func (Environment) Arch() string { return runtime.GOARCH }

// HomeDir returns the user's home directory.
func (Environment) HomeDir() string { return paths.HomeDir() }
