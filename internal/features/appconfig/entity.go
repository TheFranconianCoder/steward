// Package appconfig contains Steward's own configuration entity and use cases.
package appconfig

import "fmt"

// Config is the user-editable Steward configuration.
type Config struct {
	OpenGUIOnStart  bool
	CheckForUpdates bool
	AutoStart       bool
	Theme           string
}

// Default is used when no config file exists yet.
func Default() Config {
	return Config{
		OpenGUIOnStart:  false,
		CheckForUpdates: true,
		Theme:           "auto",
	}
}

// Validate checks enum-like values.
func Validate(cfg Config) error {
	switch cfg.Theme {
	case "light", "dark", "auto":
		return nil
	default:
		return fmt.Errorf("theme %q must be light, dark or auto", cfg.Theme)
	}
}
