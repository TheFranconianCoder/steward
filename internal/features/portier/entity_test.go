package portier

import "testing"

func TestConfigDefaultsAndValidation(t *testing.T) {
	cfg := DefaultConfig()
	if err := ValidateConfig(cfg); err != nil {
		t.Fatalf("default config must be valid: %v", err)
	}
	if cfg.DefaultIP != "127.0.0.231" || cfg.PortMin != 40000 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	cfg.PortMax = 41000
	cfg.AllowNonLoopback = true
	cfg.DefaultIP = "0.0.0.0"
	if err := ValidateConfig(cfg); err == nil {
		t.Fatal("unspecified bind address must be rejected")
	}
	cfg.DefaultIP = "192.168.1.10"
	cfg.AllowNonLoopback = false
	if err := ValidateConfig(cfg); err == nil {
		t.Fatal("non-loopback IP without opt-in must be rejected")
	}
	bad := DefaultConfig()
	bad.StartTimeout = "soon"
	if err := ValidateConfig(bad); err == nil {
		t.Fatal("invalid duration must fail")
	}
}

func TestAppValidation(t *testing.T) {
	app := App{
		Name:      "roughcast",
		Runner:    "mise",
		Mise:      &MiseRunner{Tool: "roughcast", Dir: "/home/me/Code/roughcast"},
		Args:      []string{"serve"},
		Cwd:       "/home/me/Code/roughcast",
		Mode:      "lazy",
		Transport: "auto",
		Health:    "/api/v1/status",
		Quit:      "/api/v1/quit",
		OpenPath:  "/",
		Env:       []KeyValue{{Key: "MISE_NOT_FOUND_AUTO_INSTALL", Value: "0"}},
	}
	if err := ValidateApp(app); err != nil {
		t.Fatalf("valid app rejected: %v", err)
	}
	invalid := app
	invalid.Name = "Bad Name"
	if err := ValidateApp(invalid); err == nil {
		t.Fatal("invalid app name must fail")
	}
	badEnv := app
	badEnv.Env = []KeyValue{{Key: "A=B", Value: "x"}}
	if err := ValidateApp(badEnv); err == nil {
		t.Fatal("invalid env key must fail")
	}
	normalized := NormalizeApp(App{Name: "demo", Runner: "command", Command: "/bin/true"})
	if normalized.Contract != 1 || normalized.Mode != "lazy" || normalized.Transport != "auto" || normalized.Env == nil {
		t.Fatalf("normalization incomplete: %+v", normalized)
	}
}
