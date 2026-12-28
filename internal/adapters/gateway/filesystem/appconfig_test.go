package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheFranconianCoder/steward/internal/features/appconfig"
)

func TestAppConfigStoreDefaultsAndRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	store := AppConfigStore{Path: path}
	cfg, exists, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if exists || cfg != appconfig.Default() {
		t.Fatalf("missing config should return defaults: exists=%v cfg=%+v", exists, cfg)
	}
	want := appconfig.Config{OpenGUIOnStart: true, CheckForUpdates: false, AutoStart: true, Theme: "dark"}
	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}
	got, exists, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !exists || got != want {
		t.Fatalf("roundtrip mismatch: exists=%v got=%+v want=%+v", exists, got, want)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %o, want 600", info.Mode().Perm())
	}
	if err := store.Save(appconfig.Config{Theme: "sepia"}); err == nil {
		t.Fatal("invalid theme must not be saved")
	}
}

func TestAppConfigStoreReportsParseErrors(t *testing.T) {
	dir := t.TempDir()
	badPath := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(badPath, []byte("theme = \"dark\"\nbroken\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := AppConfigStore{Path: badPath}
	_, exists, err := store.Load()
	if err == nil || !exists {
		t.Fatalf("expected parse error with exists=true, got exists=%v err=%v", exists, err)
	}
	badValue := filepath.Join(dir, "bad-value.toml")
	if err := os.WriteFile(badValue, []byte("auto_start = maybe\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = (AppConfigStore{Path: badValue}).Load()
	if err == nil || !strings.Contains(err.Error(), "auto_start") {
		t.Fatalf("expected auto_start parse error, got %v", err)
	}
}
