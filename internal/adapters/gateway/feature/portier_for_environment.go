package feature

import (
	"context"

	"github.com/TheFranconianCoder/steward/internal/features/portier"
)

// PortierForEnvironment implements environment.Portier with the portier feature.
type PortierForEnvironment struct {
	portier *portier.UseCases
}

// NewPortierForEnvironment bridges Portier runtime facts to environment queries.
func NewPortierForEnvironment(p *portier.UseCases) *PortierForEnvironment {
	return &PortierForEnvironment{portier: p}
}

// RuntimeInfo returns the binary path and version when Portier is installed.
func (g *PortierForEnvironment) RuntimeInfo(ctx context.Context) (binary, version string) {
	binary = g.portier.FindBinary(ctx)
	if binary == "" {
		return "", ""
	}
	if value, err := g.portier.Version(ctx); err == nil {
		version = value
	}

	return binary, version
}
