package appconfig

// Store is the outgoing boundary that persists Steward's configuration.
type Store interface {
	Load() (Config, bool, error)
	Save(Config) error
}

// AutoStart is the outgoing boundary for login autostart registration.
type AutoStart interface {
	Apply(enabled bool) error
}
