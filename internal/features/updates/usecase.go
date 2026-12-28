package updates

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

const (
	selfCheckTimeout = 30 * time.Second
	toolCheckTimeout = 90 * time.Second
)

// UseCases performs and caches periodic mise and Steward update checks.
type UseCases struct {
	Tools         ToolUpdateSource
	Releases      ReleaseChecker
	Versions      VersionVerifier
	States        StateRepository
	Version       string
	Now           func() time.Time
	SelfInstaller SelfInstaller
	ReopenMarker  ReopenMarker
	Notifier      SelfUpdateNotifier
	Host          TrayEnvironment
}

// New creates the update use cases around their gateways.
func New(deps Dependencies) *UseCases {
	return &UseCases{
		Tools:         deps.Tools,
		Releases:      deps.Releases,
		Versions:      deps.Versions,
		States:        deps.States,
		Version:       deps.Version,
		Now:           time.Now,
		SelfInstaller: deps.SelfInstaller,
		ReopenMarker:  deps.ReopenMarker,
		Notifier:      deps.Notifier,
		Host:          deps.Host,
	}
}

// LoadState reads the cached update state; a missing or invalid file is empty.
func (u *UseCases) LoadState() State {
	if u.States == nil {
		return State{Outdated: []Outdated{}}
	}
	state := u.States.Load()
	if state.Outdated == nil {
		state.Outdated = []Outdated{}
	}
	state.LastError = compactProblem(state.LastError)

	return state
}

// SaveState persists the cached update state.
func (u *UseCases) SaveState(state State) error {
	if u.States == nil {
		return nil
	}
	if state.Outdated == nil {
		state.Outdated = []Outdated{}
	}

	return u.States.Save(state)
}

// Check performs a full update check and persists the result. fresh asks the
// tool source to bypass remote version caches for a user-requested check.
func (u *UseCases) Check(ctx context.Context, fresh bool) State {
	now := time.Now
	if u.Now != nil {
		now = u.Now
	}
	state := State{
		LastCheck: now().UTC(),
		Outdated:  []Outdated{},
	}
	var problems []string

	state.Self = SelfStatus{Current: u.Version}
	selfCtx, cancelSelf := context.WithTimeout(ctx, selfCheckTimeout)
	if u.Versions != nil {
		state.Self.ReleaseVerified = u.Versions.VersionExists(selfCtx, u.Version)
	}
	if u.Releases != nil {
		release, err := u.Releases.Check(selfCtx, u.Version)
		if err != nil {
			problems = append(problems, compactProblem(err.Error()))
		} else if release != nil {
			state.Self.Available = true
			state.Self.Version = release.Version
			state.Self.Notes = release.Notes
			state.Self.AssetName = release.AssetName
			state.Self.ReleaseURL = release.ReleaseURL
			if !release.PublishedAt.IsZero() {
				state.Self.PublishedAt = release.PublishedAt.UTC().Format(time.RFC3339)
			}
		}
	}
	cancelSelf()

	if u.Tools == nil || !u.Tools.Installed() {
		problems = append(problems, "mise is not installed")
	} else {
		toolCtx, cancelTools := context.WithTimeout(ctx, toolCheckTimeout)
		outdated, err := u.Tools.OutdatedGlobal(toolCtx, fresh)
		cancelTools()
		if err != nil {
			problems = append(problems, compactProblem(err.Error()))
		} else if outdated != nil {
			state.Outdated = outdated
		}
	}
	if len(problems) > 0 {
		state.LastError = strings.Join(problems, "; ")
	}
	if u.States != nil {
		if err := u.SaveState(state); err != nil {
			log.Printf("save update state: %v", err)
		}
	}

	return state
}

// CheckIfDue runs Check when forced or when the last check is at least the interval old.
// Forced checks also bypass remote version caches.
func (u *UseCases) CheckIfDue(ctx context.Context, force bool) (State, bool) {
	if !force {
		current := u.LoadState()
		now := time.Now()
		if u.Now != nil {
			now = u.Now()
		}
		if !Due(current.LastCheck, now) {
			return current, false
		}
	}

	return u.Check(ctx, force), true
}

// InstallSelfUpdate downloads and stages the latest Steward release, then
// hands off to the updater helper to swap the binary or .app bundle and
// relaunch Steward.
func (u *UseCases) InstallSelfUpdate() (SelfUpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	state := u.LoadState()
	result := SelfUpdateResult{}
	release, err := u.SelfInstaller.Check(ctx)
	if err != nil {
		result.Error = err.Error()

		return result, nil
	}
	if release == nil {
		result.Error = "no Steward update is available"

		return result, nil
	}
	if err := u.SelfInstaller.DownloadAndInstall(ctx); err != nil {
		result.Error = err.Error()

		return result, nil
	}
	result.Success = true
	result.Output = fmt.Sprintf("Steward %s installed. Restarting…", release.Version)
	result.RestartScheduled = true
	state.Self.Available = false
	state.Self.Version = ""
	state.Self.Current = release.Version
	state.Self.ReleaseVerified = true
	if err := u.SaveState(state); err != nil {
		log.Printf("save update state: %v", err)
	}
	if u.ReopenMarker != nil {
		if err := u.ReopenMarker.Write(); err != nil {
			log.Printf("write updater reopen marker: %v", err)
			result.Warnings = append(result.Warnings, fmt.Sprintf("reopen marker: %v", err))
		}
	}
	trayManaged := u.Host != nil && u.Host.TrayManaged()
	if trayManaged && u.Notifier != nil {
		u.Notifier.UpdaterRestarting()
	}
	go func() {
		// Let the in-flight Wails call return its result before quitting.
		time.Sleep(350 * time.Millisecond)
		if err := u.SelfInstaller.Restart(context.Background()); err != nil {
			log.Printf("restart Steward after update: %v", err)
			if u.ReopenMarker != nil {
				u.ReopenMarker.Clear()
			}
			if trayManaged && u.Notifier != nil {
				u.Notifier.UpdaterRestartFailed()
			}
		}
	}()

	return result, nil
}
