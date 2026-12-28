package system

import (
	"github.com/TheFranconianCoder/steward/internal/infrastructure/autostart"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/paths"
)

// AutoStart applies login autostart registration for the running executable.
type AutoStart struct{}

// Apply registers or removes Steward's autostart entry.
func (AutoStart) Apply(enabled bool) error {
	return autostart.Apply(enabled, paths.LauncherPath())
}
