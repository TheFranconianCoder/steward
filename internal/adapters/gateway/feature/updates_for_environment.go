package feature

import (
	"github.com/TheFranconianCoder/steward/internal/features/updates"
)

// UpdatesForEnvironment implements environment.Updates with the updates feature.
type UpdatesForEnvironment struct {
	updates *updates.UseCases
	version string
}

// NewUpdatesForEnvironment bridges release verification to environment queries.
func NewUpdatesForEnvironment(u *updates.UseCases, version string) *UpdatesForEnvironment {
	return &UpdatesForEnvironment{updates: u, version: version}
}

// ReleaseVerified reports whether the running version matches a verified release.
func (g *UpdatesForEnvironment) ReleaseVerified() bool {
	return g.updates.LoadState().Reconciled(g.version).Self.ReleaseVerified
}
