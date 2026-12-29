//go:build linux

package autostart

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyEnablesAndDisablesAutostart(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	execPath := "/opt/steward/latest/steward"
	autostartDir := filepath.Join(configHome, "autostart")
	path := filepath.Join(autostartDir, "io.github.thefranconiancoder.steward.desktop")
	legacyPath := filepath.Join(autostartDir, "steward.desktop")
	if err := os.MkdirAll(autostartDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, []byte("legacy"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Apply(false, execPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("disable should remove %s, got err=%v", path, err)
	}
	if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
		t.Fatalf("disable should remove legacy %s, got err=%v", legacyPath, err)
	}
	if err := os.WriteFile(legacyPath, []byte("legacy"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Apply(true, execPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
		t.Fatalf("enable should remove legacy %s, got err=%v", legacyPath, err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(blob)
	if !strings.Contains(text, "Name=Steward") || !strings.Contains(text, "X-GNOME-Autostart-enabled=true") || !strings.Contains(text, "Exec="+execPath+"\n") {
		t.Fatalf("unexpected autostart entry:\n%s", text)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("autostart mode = %o, want 644", info.Mode().Perm())
	}
	if err := os.WriteFile(legacyPath, []byte("legacy"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Apply(true, execPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
		t.Fatalf("unchanged enable should remove legacy %s, got err=%v", legacyPath, err)
	}
	if err := Apply(false, execPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("autostart file still exists: %v", err)
	}
}
