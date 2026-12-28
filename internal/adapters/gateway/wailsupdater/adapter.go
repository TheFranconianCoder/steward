// Package wailsupdater adapts Wails' native updater to the application
// self-update boundary.
package wailsupdater

import (
	"context"
	"errors"
	"sync"

	"github.com/TheFranconianCoder/steward/internal/features/updates"
	wailsup "github.com/wailsapp/wails/v3/pkg/updater"
)

// ErrNotConfigured matches the original GUI message when the updater could
// not be initialized.
var ErrNotConfigured = errors.New("Steward updater is not configured") //nolint:staticcheck // user-facing message names Steward

// Adapter binds an initialized Wails updater after app startup.
type Adapter struct {
	mu    sync.RWMutex
	inner *wailsup.Updater
}

// New creates an unbound updater adapter.
func New() *Adapter {
	return &Adapter{}
}

// Set binds the Wails updater once the Wails GUI initialized it.
func (a *Adapter) Set(inner *wailsup.Updater) {
	a.mu.Lock()
	a.inner = inner
	a.mu.Unlock()
}

func (a *Adapter) current() *wailsup.Updater {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.inner
}

// Check asks Wails' updater for an available Steward release.
func (a *Adapter) Check(ctx context.Context) (*updates.SelfRelease, error) {
	inner := a.current()
	if inner == nil {
		return nil, ErrNotConfigured
	}
	release, err := inner.Check(ctx)
	if err != nil {
		return nil, err
	}
	if release == nil {
		return nil, nil
	}

	return &updates.SelfRelease{Version: release.Version}, nil
}

// DownloadAndInstall stages and installs the available release.
func (a *Adapter) DownloadAndInstall(ctx context.Context) error {
	inner := a.current()
	if inner == nil {
		return ErrNotConfigured
	}

	return inner.DownloadAndInstall(ctx)
}

// Restart hands the staged payload to the updater helper and quits.
func (a *Adapter) Restart(ctx context.Context) error {
	inner := a.current()
	if inner == nil {
		return ErrNotConfigured
	}

	return inner.Restart(ctx)
}
