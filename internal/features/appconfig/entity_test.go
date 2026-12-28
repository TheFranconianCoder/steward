package appconfig

import "testing"

func TestValidateRejectsUnknownTheme(t *testing.T) {
	if err := Validate(Default()); err != nil {
		t.Fatalf("default config must be valid: %v", err)
	}
	cfg := Default()
	cfg.Theme = "sepia"
	if err := Validate(cfg); err == nil {
		t.Fatal("unknown theme must be rejected")
	}
}
