package feature

import (
	"context"

	"github.com/TheFranconianCoder/steward/internal/features/environment"
	"github.com/TheFranconianCoder/steward/internal/features/mise"
)

// MiseForEnvironment implements environment.Mise with the mise feature.
type MiseForEnvironment struct {
	mise *mise.UseCases
}

// NewMiseForEnvironment bridges mise facts to environment queries.
func NewMiseForEnvironment(m *mise.UseCases) *MiseForEnvironment {
	return &MiseForEnvironment{mise: m}
}

// Installed reports whether mise is available.
func (g *MiseForEnvironment) Installed() bool { return g.mise.Installed() }

// Version returns the installed mise version.
func (g *MiseForEnvironment) Version(ctx context.Context) (string, error) {
	return g.mise.Version(ctx)
}

// InstallURL returns mise's installation documentation URL.
func (g *MiseForEnvironment) InstallURL() string { return mise.InstallURL }

// Install runs the mise installer and maps the boundary result.
func (g *MiseForEnvironment) Install(ctx context.Context) (environment.CommandResult, error) {
	res, err := g.mise.Install(ctx)

	return environment.CommandResult{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: res.ExitCode}, err
}
