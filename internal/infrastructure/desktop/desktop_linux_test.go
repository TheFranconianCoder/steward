//go:build linux

package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureWritesDesktopEntryAndIcon(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	appID := "io.github.thefranconiancoder.steward"
	icon := []byte("fake png")
	execPath := "/opt/steward/latest/steward"
	if err := EnsureDesktopEntry(appID, icon, execPath); err != nil {
		t.Fatal(err)
	}
	desktopPath := filepath.Join(dataHome, "applications", appID+".desktop")
	entry, err := os.ReadFile(desktopPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(entry)
	if !strings.Contains(text, "Name=Steward") || !strings.Contains(text, "StartupWMClass="+appID) {
		t.Fatalf("desktop entry incomplete:\n%s", text)
	}
	if !strings.Contains(text, "Exec="+execPath+"\n") {
		t.Fatalf("desktop entry does not invoke the launcher path:\n%s", text)
	}
	iconPath := filepath.Join(dataHome, "icons", "hicolor", "512x512", "apps", appID+".png")
	if !strings.Contains(text, "Icon="+iconPath) {
		t.Fatalf("desktop entry does not point at icon:\n%s", text)
	}
	gotIcon, err := os.ReadFile(iconPath)
	if err != nil || string(gotIcon) != string(icon) {
		t.Fatalf("icon not written: %q err=%v", gotIcon, err)
	}
	infoBefore, _ := os.Stat(desktopPath)
	if err := EnsureDesktopEntry(appID, icon, execPath); err != nil {
		t.Fatal(err)
	}
	infoAfter, _ := os.Stat(desktopPath)
	if !infoBefore.ModTime().Equal(infoAfter.ModTime()) {
		t.Fatal("unchanged desktop entry was rewritten")
	}

	newExecPath := "/home/me/Code/steward/bin/steward"
	if err := EnsureDesktopEntry(appID, icon, newExecPath); err != nil {
		t.Fatal(err)
	}
	entry, err = os.ReadFile(desktopPath)
	if err != nil {
		t.Fatal(err)
	}
	text = string(entry)
	if !strings.Contains(text, "Exec="+newExecPath+"\n") {
		t.Fatalf("desktop entry was not updated for the new executable path:\n%s", text)
	}
	if strings.Contains(text, "Exec="+execPath+"\n") {
		t.Fatalf("old executable path remained in desktop entry:\n%s", text)
	}
}
