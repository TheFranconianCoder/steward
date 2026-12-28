package feature

import (
	"context"

	misecligateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/misecli"
	"github.com/TheFranconianCoder/steward/internal/features/portier"
)

// MiseForPortier implements portier.ToolResolver with the mise CLI gateway.
type MiseForPortier struct {
	cli *misecligateway.Gateway
}

// NewMiseForPortier bridges mise tool installation and lookup to portier.
func NewMiseForPortier(cli *misecligateway.Gateway) *MiseForPortier {
	return &MiseForPortier{cli: cli}
}

// Installed reports whether mise is available.
func (g *MiseForPortier) Installed() bool { return g.cli.FindBinary() != "" }

// Binary returns the resolved mise executable path.
func (g *MiseForPortier) Binary() string { return g.cli.FindBinary() }

// Which resolves a tool executable through mise.
func (g *MiseForPortier) Which(ctx context.Context, tool string) (string, error) {
	return g.cli.Which(ctx, tool)
}

// UseGlobal maps the mise command result onto the portier boundary DTO.
func (g *MiseForPortier) UseGlobal(ctx context.Context, spec string) (portier.CommandResult, error) {
	res, err := g.cli.UseGlobal(ctx, spec)

	return portier.CommandResult{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: res.ExitCode}, err
}
