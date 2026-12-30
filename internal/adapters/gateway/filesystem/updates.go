package filesystem

import (
	"encoding/json"
	"os"
	"time"

	"github.com/TheFranconianCoder/steward/internal/features/updates"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/atomicfile"
)

// UpdatesStateRepository persists the cached update state as JSON.
type UpdatesStateRepository struct {
	Path string
}

// NewUpdatesStateRepository creates a JSON-backed update state repository.
func NewUpdatesStateRepository(path string) UpdatesStateRepository {
	return UpdatesStateRepository{Path: path}
}

type updateSourceFile struct {
	Type string `json:"type"`
	Path string `json:"path"`
}

type updateOutdatedFile struct {
	Name      string            `json:"name"`
	Requested string            `json:"requested"`
	Current   *string           `json:"current"`
	Bump      *string           `json:"bump"`
	Latest    string            `json:"latest"`
	Source    *updateSourceFile `json:"source,omitempty"`
}

type updateSelfFile struct {
	ReleaseVerified bool      `json:"releaseVerified"`
	Current         string    `json:"current"`
	Available       bool      `json:"available"`
	Version         string    `json:"version,omitempty"`
	ReleaseURL      string    `json:"releaseUrl,omitempty"`
	Notes           string    `json:"notes,omitempty"`
	PublishedAt     string    `json:"publishedAt,omitempty"`
	AssetName       string    `json:"assetName,omitempty"`
	LastCheck       time.Time `json:"lastCheck,omitempty"`
	LastError       string    `json:"lastError,omitempty"`
}

type updateStateFile struct {
	LastCheck time.Time            `json:"lastCheck"`
	Outdated  []updateOutdatedFile `json:"outdated"`
	Self      updateSelfFile       `json:"self"`
	LastError string               `json:"lastError,omitempty"`
}

// Load reads the cached state; a missing or invalid file is empty state.
func (r UpdatesStateRepository) Load() updates.State {
	state := updates.State{Outdated: []updates.Outdated{}}
	blob, err := os.ReadFile(r.Path)
	if err != nil {
		return state
	}
	var file updateStateFile
	if err := json.Unmarshal(blob, &file); err != nil {
		return updates.State{Outdated: []updates.Outdated{}}
	}
	state.LastCheck = file.LastCheck
	state.LastError = file.LastError
	state.Self = updates.SelfStatus{
		ReleaseVerified: file.Self.ReleaseVerified,
		Current:         file.Self.Current,
		Available:       file.Self.Available,
		Version:         file.Self.Version,
		ReleaseURL:      file.Self.ReleaseURL,
		Notes:           file.Self.Notes,
		PublishedAt:     file.Self.PublishedAt,
		AssetName:       file.Self.AssetName,
		LastCheck:       file.Self.LastCheck,
		LastError:       file.Self.LastError,
	}
	state.Outdated = make([]updates.Outdated, 0, len(file.Outdated))
	for _, item := range file.Outdated {
		mapped := updates.Outdated{
			Name:      item.Name,
			Requested: item.Requested,
			Current:   item.Current,
			Bump:      item.Bump,
			Latest:    item.Latest,
		}
		if item.Source != nil {
			mapped.Source = &updates.ToolSource{Type: item.Source.Type, Path: item.Source.Path}
		}
		state.Outdated = append(state.Outdated, mapped)
	}

	return state
}

// Save writes the state atomically.
func (r UpdatesStateRepository) Save(state updates.State) error {
	file := updateStateFile{
		LastCheck: state.LastCheck,
		Outdated:  make([]updateOutdatedFile, 0, len(state.Outdated)),
		Self: updateSelfFile{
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
		mapped := updateOutdatedFile{
			Name:      item.Name,
			Requested: item.Requested,
			Current:   item.Current,
			Bump:      item.Bump,
			Latest:    item.Latest,
		}
		if item.Source != nil {
			mapped.Source = &updateSourceFile{Type: item.Source.Type, Path: item.Source.Path}
		}
		file.Outdated = append(file.Outdated, mapped)
	}
	blob, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	blob = append(blob, '\n')

	return atomicfile.Write(r.Path, blob, 0o600)
}
