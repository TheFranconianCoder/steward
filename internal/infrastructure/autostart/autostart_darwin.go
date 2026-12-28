//go:build darwin

// Package autostart manages the per-user login autostart registration.
package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const launchAgentLabel = "io.github.thefranconiancoder.steward"

// Apply registers or removes Steward's LaunchAgent for the current user.
// execPath is the resolved installed executable path.
func Apply(enabled bool, execPath string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("autostart: %w", err)
	}
	dir := filepath.Join(home, "Library", "LaunchAgents")
	path := filepath.Join(dir, launchAgentLabel+".plist")
	if !enabled {
		_ = exec.Command("launchctl", "unload", "-w", path).Run()
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("autostart: remove %s: %w", path, err)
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
	body := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key><array><string>%s</string></array>
  <key>RunAtLoad</key><true/>
</dict>
</plist>
`, launchAgentLabel, xmlEscape(execPath))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return err
	}
	_ = exec.Command("launchctl", "unload", "-w", path).Run()
	_ = exec.Command("launchctl", "load", "-w", path).Run()
	return nil
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
