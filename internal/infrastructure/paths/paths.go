// Package paths resolves Steward's user-facing configuration and state files.
package paths

import (
	"os"
	"path/filepath"
	"runtime"
)

// ConfigDir returns the directory that holds Steward's own configuration.
func ConfigDir() string {
	if dir := os.Getenv("STEWARD_CONFIG_DIR"); dir != "" {
		return dir
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = filepath.Join(mustHome(), ".config")
	}

	return filepath.Join(base, "steward")
}

// ConfigFile returns the Steward config.toml path.
func ConfigFile() string {
	return filepath.Join(ConfigDir(), "config.toml")
}

// StateDir returns the directory for cached update state.
func StateDir() string {
	if dir := os.Getenv("STEWARD_STATE_DIR"); dir != "" {
		return dir
	}
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, "steward")
	}
	if runtime.GOOS == "windows" {
		if base, err := os.UserCacheDir(); err == nil {
			return filepath.Join(base, "steward")
		}
	}

	return filepath.Join(mustHome(), ".local", "state", "steward")
}

// UpdateStateFile returns the JSON file that caches update checks.
func UpdateStateFile() string {
	return filepath.Join(StateDir(), "updates.json")
}

// WindowStateFile returns the JSON file that remembers the window state.
func WindowStateFile() string {
	return filepath.Join(StateDir(), "window.json")
}

// LogFile returns the log file written when the Linux tray is detached from
// a terminal.
func LogFile() string {
	return filepath.Join(StateDir(), "steward.log")
}

// ReopenMarkerFile returns the marker consumed by a freshly swapped update so
// the relaunched tray reopens the GUI that initiated the update.
func ReopenMarkerFile() string {
	return filepath.Join(StateDir(), "reopen-gui-after-update")
}

// WriteReopenMarker records that the next tray start should open the GUI.
func WriteReopenMarker() error {
	path := ReopenMarkerFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	return os.WriteFile(path, []byte("1\n"), 0o600)
}

// ConsumeReopenMarker removes and reports the reopen marker.
func ConsumeReopenMarker() bool {
	path := ReopenMarkerFile()
	if _, err := os.Stat(path); err != nil {
		return false
	}
	//nolint:errcheck // best-effort removal of the marker
	_ = os.Remove(path)

	return true
}

// ClearReopenMarker removes the reopen marker after a failed update restart.
func ClearReopenMarker() {
	//nolint:errcheck // best-effort removal of the marker
	_ = os.Remove(ReopenMarkerFile())
}

// MiseConfigDir returns mise's user config directory. Project configs are
// intentionally never part of Steward's config editor.
func MiseConfigDir() string {
	if dir := os.Getenv("MISE_CONFIG_DIR"); dir != "" {
		return dir
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = filepath.Join(mustHome(), ".config")
	}

	return filepath.Join(base, "mise")
}

// PortierConfigDir returns Portier's user config directory.
func PortierConfigDir() string {
	if dir := os.Getenv("PORTIER_CONFIG_DIR"); dir != "" {
		return dir
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = filepath.Join(mustHome(), ".config")
	}

	return filepath.Join(base, "portier")
}

// HomeDir returns the user's home directory.
func HomeDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}

	return mustHome()
}

func mustHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}

	return home
}

// LauncherPath returns the resolved executable path used by desktop entries,
// autostart registrations, and the GUI child process.
func LauncherPath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}

	return resolvePath(exe)
}

func resolvePath(path string) string {
	if path == "" {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}

	return filepath.Clean(path)
}
