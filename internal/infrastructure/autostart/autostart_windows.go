//go:build windows

// Package autostart manages the per-user login autostart registration.
package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	runKey    = `Software\Microsoft\Windows\CurrentVersion\Run`
	valueName = "Steward"
)

// Apply registers or removes Steward in the current user's Run key.
// execPath is the resolved installed executable path.
func Apply(enabled bool, execPath string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("autostart: open Run key: %w", err)
	}
	defer key.Close()
	if !enabled {
		if err := key.DeleteValue(valueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("autostart: delete %s: %w", valueName, err)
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
		return err
	} else {
		execPath = exe
	}
	return key.SetStringValue(valueName, fmt.Sprintf(`"%s"`, execPath))
}
