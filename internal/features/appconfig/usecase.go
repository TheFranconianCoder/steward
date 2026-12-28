package appconfig

import "fmt"

// UseCases loads and saves Steward's own configuration.
type UseCases struct {
	store     Store
	autoStart AutoStart
}

// New creates the config use cases around a store and autostart gateway.
func New(store Store, autoStart AutoStart) *UseCases {
	return &UseCases{store: store, autoStart: autoStart}
}

// Load returns the current config and whether it already exists.
func (u *UseCases) Load() (Config, bool, error) {
	return u.store.Load()
}

// Get loads the config, creating defaults on first use when missing.
func (u *UseCases) Get() (Config, error) {
	cfg, exists, err := u.store.Load()
	if err != nil {
		return cfg, err
	}
	if !exists {
		if err := u.store.Save(cfg); err != nil {
			return cfg, err
		}
	}

	return cfg, nil
}

// Save validates and persists the config, then applies autostart registration.
func (u *UseCases) Save(cfg Config) (Config, error) {
	if err := Validate(cfg); err != nil {
		return Config{}, err
	}
	if err := u.store.Save(cfg); err != nil {
		return Config{}, err
	}
	if u.autoStart != nil {
		if err := u.autoStart.Apply(cfg.AutoStart); err != nil {
			return cfg, fmt.Errorf("autostart: %w", err)
		}
	}

	return cfg, nil
}
