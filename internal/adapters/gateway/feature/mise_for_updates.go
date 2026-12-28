// Package feature contains interface adapters that translate between feature
// modules and injected infrastructure without letting one feature import another.
package feature

import (
	"context"

	misecligateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/misecli"
	"github.com/TheFranconianCoder/steward/internal/features/mise"
	"github.com/TheFranconianCoder/steward/internal/features/updates"
)

// MiseForUpdates implements updates.ToolUpdateSource with the mise CLI gateway.
type MiseForUpdates struct {
	cli *misecligateway.Gateway
}

// NewMiseForUpdates bridges mise outdated lookups to the updates feature.
func NewMiseForUpdates(cli *misecligateway.Gateway) *MiseForUpdates {
	return &MiseForUpdates{cli: cli}
}

// Installed reports whether mise is available.
func (g *MiseForUpdates) Installed() bool { return g.cli.FindBinary() != "" }

// OutdatedGlobal maps mise outdated entities onto the updates boundary DTO.
func (g *MiseForUpdates) OutdatedGlobal(ctx context.Context, fresh bool) ([]updates.Outdated, error) {
	var items []mise.Outdated
	var err error
	if fresh {
		items, err = g.cli.OutdatedGlobalFresh(ctx)
	} else {
		items, err = g.cli.OutdatedGlobal(ctx)
	}
	if err != nil {
		return nil, err
	}
	out := make([]updates.Outdated, 0, len(items))
	for _, item := range items {
		mapped := updates.Outdated{
			Name:      item.Name,
			Requested: item.Requested,
			Latest:    item.Latest,
		}
		if item.Current != nil {
			value := *item.Current
			mapped.Current = &value
		}
		if item.Bump != nil {
			value := *item.Bump
			mapped.Bump = &value
		}
		if item.Source != nil {
			mapped.Source = &updates.ToolSource{Type: item.Source.Type, Path: item.Source.Path}
		}
		out = append(out, mapped)
	}

	return out, nil
}
