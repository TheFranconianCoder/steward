package feature

import (
	"context"

	"github.com/TheFranconianCoder/steward/internal/features/mise"
	"github.com/TheFranconianCoder/steward/internal/features/portier"
)

// PortierForMise implements mise.Portier with the portier feature.
type PortierForMise struct {
	portier *portier.UseCases
}

// NewPortierForMise bridges Portier runtime and manifest operations to mise.
func NewPortierForMise(p *portier.UseCases) *PortierForMise {
	return &PortierForMise{portier: p}
}

// Status returns the Portier runtime status subset needed by mise.
func (g *PortierForMise) Status(ctx context.Context) mise.PortierRuntime {
	status := g.portier.GetStatus(ctx)

	return mise.PortierRuntime{Installed: status.Installed, DaemonRunning: status.DaemonRunning}
}

// ListApps maps Portier manifests to the mise boundary references.
func (g *PortierForMise) ListApps(ctx context.Context) ([]mise.PortierApp, error) {
	_ = ctx
	apps, err := g.portier.ListApps()
	if err != nil {
		return nil, err
	}
	out := make([]mise.PortierApp, 0, len(apps))
	for _, app := range apps {
		ref := mise.PortierApp{Name: app.Name, Runner: app.Runner, Path: app.Path}
		if app.Mise != nil {
			ref.MiseTool = app.Mise.Tool
		}
		out = append(out, ref)
	}

	return out, nil
}

// RegisterManifest registers an existing manifest file.
func (g *PortierForMise) RegisterManifest(ctx context.Context, manifestPath string) (string, error) {
	return g.portier.RegisterManifest(ctx, manifestPath)
}
