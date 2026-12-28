package system

import "github.com/TheFranconianCoder/steward/internal/infrastructure/paths"

// ReopenMarker persists the GUI reopen request across a self-update restart.
type ReopenMarker struct{}

// Write records that the next tray start should open the GUI.
func (ReopenMarker) Write() error { return paths.WriteReopenMarker() }

// Clear removes the reopen marker after a failed update restart.
func (ReopenMarker) Clear() { paths.ClearReopenMarker() }
