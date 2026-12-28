// Package filesystem provides file-backed implementations of feature ports
// and repositories.
package filesystem

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/TheFranconianCoder/steward/internal/features/appconfig"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/atomicfile"
)

// AppConfigStore persists Steward's config.toml.
type AppConfigStore struct {
	Path string
}

func (s AppConfigStore) Load() (appconfig.Config, bool, error) {
	cfg := appconfig.Default()
	blob, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, false, nil
	}
	if err != nil {
		return cfg, true, err
	}
	cfg = appconfig.Default()
	for line := range strings.SplitSeq(string(blob), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return appconfig.Default(), true, fmt.Errorf("parse %s: invalid line %q", s.Path, line)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "open_gui_on_start":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return appconfig.Default(), true, fmt.Errorf("parse %s: %s: %w", s.Path, key, err)
			}
			cfg.OpenGUIOnStart = parsed
		case "check_for_updates":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return appconfig.Default(), true, fmt.Errorf("parse %s: %s: %w", s.Path, key, err)
			}
			cfg.CheckForUpdates = parsed
		case "auto_start":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return appconfig.Default(), true, fmt.Errorf("parse %s: %s: %w", s.Path, key, err)
			}
			cfg.AutoStart = parsed
		case "theme":
			parsed, err := strconv.Unquote(value)
			if err != nil {
				return appconfig.Default(), true, fmt.Errorf("parse %s: %s: %w", s.Path, key, err)
			}
			cfg.Theme = parsed
		}
	}
	if err := appconfig.Validate(cfg); err != nil {
		return appconfig.Default(), true, err
	}

	return cfg, true, nil
}

func (s AppConfigStore) Save(cfg appconfig.Config) error {
	if err := appconfig.Validate(cfg); err != nil {
		return err
	}
	content := fmt.Sprintf(`# Steward configuration

# Open the window automatically when the tray starts.
open_gui_on_start = %t

# Check mise and Steward updates every 6 hours in the background.
check_for_updates = %t

# Register Steward to start with the user session.
auto_start = %t

# Interface theme: light, dark or auto.
theme = %q
`, cfg.OpenGUIOnStart, cfg.CheckForUpdates, cfg.AutoStart, cfg.Theme)

	return atomicfile.Write(s.Path, []byte(content), 0o600)
}
