//go:build linux

// Package desktop installs the per-user desktop entry and icon used by Linux
// app switchers and docks. GTK4 has no per-window icon API; the compositor
// resolves the icon through the application id and matching .desktop file.
package desktop

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnsureDesktopEntry writes the icon and <appID>.desktop under the user's XDG
// data home when they are missing or stale. execPath is kept verbatim (apart
// from making it absolute).
func EnsureDesktopEntry(appID string, icon []byte, execPath string) error {
	if strings.TrimSpace(appID) == "" || len(icon) == 0 {
		return nil
	}
	if strings.TrimSpace(execPath) == "" {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		execPath = exe
	}
	exe, err := filepath.Abs(execPath)
	if err != nil {
		return err
	}

	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dataHome = filepath.Join(home, ".local", "share")
	}

	iconPath := filepath.Join(dataHome, "icons", "hicolor", "512x512", "apps", appID+".png")
	if err := writeIfChanged(iconPath, icon, 0o644); err != nil {
		return err
	}

	entry := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Steward
Comment=Local package manager for mise with Portier awareness
Exec=%s
Icon=%s
Terminal=false
Categories=Development;Utility;
StartupNotify=false
StartupWMClass=%s
`, quoteExec(exe), iconPath, appID)
	desktopPath := filepath.Join(dataHome, "applications", appID+".desktop")

	return writeIfChanged(desktopPath, []byte(entry), 0o644)
}

func quoteExec(path string) string {
	if !strings.ContainsAny(path, " \t\n\"'\\><~|&;$*?#()`") {
		return path
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range path {
		switch r {
		case '\\', '"', '`', '$':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('"')

	return b.String()
}

func writeIfChanged(path string, content []byte, mode os.FileMode) error {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, content) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".steward-desktop-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	//nolint:errcheck // best-effort cleanup of a temp file
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(mode); err != nil {
		//nolint:errcheck // already handling a write or chmod failure
		_ = tmp.Close()

		return err
	}
	if _, err := tmp.Write(content); err != nil {
		//nolint:errcheck // already handling a write or chmod failure
		_ = tmp.Close()

		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmpName, path)
}
