//go:build linux

// Package autostart manages the per-user login autostart registration.
package autostart

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	desktopEntryName       = "io.github.thefranconiancoder.steward.desktop"
	legacyDesktopEntryName = "steward.desktop"
)

// Apply registers or removes Steward's autostart entry for the current user.
// execPath is the resolved installed executable path.
func Apply(enabled bool, execPath string) error {
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("autostart: %w", err)
		}
		configHome = filepath.Join(home, ".config")
	}
	dir := filepath.Join(configHome, "autostart")
	path := filepath.Join(dir, desktopEntryName)
	legacyPath := filepath.Join(dir, legacyDesktopEntryName)
	if !enabled {
		for _, candidate := range []string{path, legacyPath} {
			if err := os.Remove(candidate); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("autostart: remove %s: %w", candidate, err)
			}
		}

		return nil
	}
	exe := strings.TrimSpace(execPath)
	if exe == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			return fmt.Errorf("autostart: executable: %w", err)
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
	}
	if exe, err := filepath.Abs(exe); err != nil {
		return fmt.Errorf("autostart: executable path: %w", err)
	} else {
		execPath = exe
	}
	body := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Steward
Comment=Local package manager for mise with Portier awareness
Exec=%s
X-GNOME-Autostart-enabled=true
Hidden=false
NoDisplay=false
Terminal=false
`, quoteExec(execPath))
	content := []byte(body)
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, content) {
		return removeLegacyEntry(legacyPath)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("autostart: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".steward-autostart-*")
	if err != nil {
		return fmt.Errorf("autostart: %w", err)
	}
	tmpName := tmp.Name()
	//nolint:errcheck // best-effort cleanup of a temp file
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o644); err != nil {
		//nolint:errcheck // already handling a write failure
		_ = tmp.Close()

		return err
	}
	if _, err := tmp.Write(content); err != nil {
		//nolint:errcheck // already handling a write failure
		_ = tmp.Close()

		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpName, path); err != nil {
		return err
	}

	return removeLegacyEntry(legacyPath)
}

func removeLegacyEntry(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("autostart: remove %s: %w", path, err)
	}

	return nil
}

func quoteExec(path string) string {
	if !strings.ContainsAny(path, " \t\n\"'\\><~|&;$*?#()`") {
		return path
	}

	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`).Replace(path) + `"`
}
