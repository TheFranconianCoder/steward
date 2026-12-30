package feature

import (
	"context"

	"github.com/TheFranconianCoder/steward/internal/features/mise"
	"github.com/TheFranconianCoder/steward/internal/features/updates"
)

// UpdatesForMise implements mise.Updates with the updates feature.
type UpdatesForMise struct {
	updates *updates.UseCases
	version string
}

// NewUpdatesForMise bridges cached and fresh update state to the mise feature.
func NewUpdatesForMise(u *updates.UseCases, version string) *UpdatesForMise {
	return &UpdatesForMise{updates: u, version: version}
}

// LoadState returns cached update state reconciled with the running version.
func (g *UpdatesForMise) LoadState() mise.UpdateState {
	return mapToMiseUpdateState(g.updates.LoadState().Reconciled(g.version))
}

// CheckTools runs a fresh mise tool update check and returns reconciled state.
// Checks started through the GUI are user-requested and must bypass mise's
// remote cache; Steward's self-update state is preserved.
func (g *UpdatesForMise) CheckTools(ctx context.Context) mise.UpdateState {
	return mapToMiseUpdateState(g.updates.CheckTools(ctx, true).Reconciled(g.version))
}

func mapToMiseUpdateState(state updates.State) mise.UpdateState {
	out := mise.UpdateState{
		LastCheck: state.LastCheck,
		Outdated:  make([]mise.Outdated, 0, len(state.Outdated)),
		Self: mise.SelfStatus{
			ReleaseVerified: state.Self.ReleaseVerified,
			Current:         state.Self.Current,
			Available:       state.Self.Available,
			Version:         state.Self.Version,
			ReleaseURL:      state.Self.ReleaseURL,
			Notes:           state.Self.Notes,
			PublishedAt:     state.Self.PublishedAt,
			AssetName:       state.Self.AssetName,
			LastCheck:       state.Self.LastCheck,
			LastError:       state.Self.LastError,
		},
		LastError: state.LastError,
	}
	for _, item := range state.Outdated {
		mapped := mise.Outdated{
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
			mapped.Source = &mise.Source{Type: item.Source.Type, Path: item.Source.Path}
		}
		out.Outdated = append(out.Outdated, mapped)
	}

	return out
}
