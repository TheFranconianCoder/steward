package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheFranconianCoder/steward/internal/features/portier"
)

func TestConfigDefaultsValidationAndRoundTrip(t *testing.T) {
	dir := t.TempDir()
	repo := NewPortierRepository(dir)
	cfg := repo.LoadConfig()
	if cfg.Exists || cfg.DefaultIP != "127.0.0.231" || cfg.PortMin != 40000 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	cfg.PortMax = 41000
	cfg.AllowNonLoopback = true
	cfg.DefaultIP = "0.0.0.0"
	if err := portier.ValidateConfig(cfg); err == nil {
		t.Fatal("unspecified bind address must be rejected")
	}
	cfg.DefaultIP = "192.168.1.10"
	cfg.AllowNonLoopback = false
	if err := portier.ValidateConfig(cfg); err == nil {
		t.Fatal("non-loopback IP without opt-in must be rejected")
	}
	cfg.AllowNonLoopback = true
	saved, err := repo.SaveConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Exists || !saved.AllowNonLoopback || saved.PortMax != 41000 {
		t.Fatalf("config not saved: %+v", saved)
	}
	info, err := os.Stat(repo.Paths().ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %o", info.Mode().Perm())
	}

	bad := portier.DefaultConfig()
	bad.StartTimeout = "soon"
	if err := portier.ValidateConfig(bad); err == nil {
		t.Fatal("invalid duration must fail")
	}
}

func TestAppsRoundTripAndValidation(t *testing.T) {
	dir := t.TempDir()
	repo := NewPortierRepository(dir)
	app := portier.App{
		Name:      "roughcast",
		Runner:    "mise",
		Mise:      &portier.MiseRunner{Tool: "roughcast", Dir: "/home/me/Code/roughcast"},
		Args:      []string{"serve"},
		Cwd:       "/home/me/Code/roughcast",
		Mode:      "lazy",
		Transport: "auto",
		Health:    "/api/v1/status",
		Quit:      "/api/v1/quit",
		OpenPath:  "/",
		Env:       []portier.KeyValue{{Key: "MISE_NOT_FOUND_AUTO_INSTALL", Value: "0"}},
	}
	saved, err := repo.SaveApp(app)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(saved.Path, "roughcast.yaml") || saved.Runner != "mise" || saved.Mise == nil {
		t.Fatalf("unexpected saved app: %+v", saved)
	}
	apps, err := repo.ListApps()
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 1 || apps[0].Name != "roughcast" || apps[0].Args[0] != "serve" || apps[0].Env[0].Value != "0" {
		t.Fatalf("apps roundtrip wrong: %+v", apps)
	}

	invalid := app
	invalid.Name = "Bad Name"
	if _, err := repo.SaveApp(invalid); err == nil {
		t.Fatal("invalid app name must fail")
	}
	badEnv := app
	badEnv.Env = []portier.KeyValue{{Key: "A=B", Value: "x"}}
	if _, err := repo.SaveApp(badEnv); err == nil {
		t.Fatal("invalid env key must fail")
	}
	if err := repo.DeleteApp(filepath.Join(dir, "..", "outside.yaml")); err == nil {
		t.Fatal("delete outside apps dir must fail")
	}
	if err := repo.DeleteApp(saved.Path); err != nil {
		t.Fatal(err)
	}
	apps, err = repo.ListApps()
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 0 {
		t.Fatalf("expected no apps after delete: %+v", apps)
	}
}

func TestLoadHandwrittenMiseEagerManifest(t *testing.T) {
	dir := t.TempDir()
	repo := NewPortierRepository(dir)
	if err := os.MkdirAll(repo.Paths().AppsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := `contract: 1
name: thought-keeper
args: [serve, --port]
mise:
  tool: tk
  dir: /home/me/Code/thought-keeper
  bin: /home/me/.local/bin/mise
  data_dir: /home/me/.local/share/mise
  config_dir: /home/me/.config/mise
  global_config: /home/me/.config/mise/config.toml
  auto_install: false
cwd: /home/me/Code/thought-keeper
origin: 127.0.0.231:41001
mode: eager
transport: unix
health: /api/v1/health
quit: /api/v1/quit
open_path: /app
min_portier: 0.1.0
env:
  SOME_KEY: value
`
	if err := os.WriteFile(filepath.Join(repo.Paths().AppsDir, "thought-keeper.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	apps, err := repo.ListApps()
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 1 {
		t.Fatalf("want 1 app, got %+v", apps)
	}
	app := apps[0]
	if app.Runner != "mise" || app.Mise == nil || app.Mise.Tool != "tk" || app.Mise.Dir != "/home/me/Code/thought-keeper" {
		t.Fatalf("mise runner not loaded: %+v", app)
	}
	if app.Mode != "eager" || len(app.Args) != 2 || app.OpenPath != "/app" || len(app.Env) != 1 {
		t.Fatalf("manifest fields not loaded: %+v", app)
	}
}
