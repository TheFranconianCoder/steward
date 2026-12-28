//go:build !linux

// Package desktop installs the per-user desktop entry used by Linux app
// switchers and docks. Other platforms use their native bundle resources.
package desktop

// Ensure is a no-op outside Linux.
func EnsureDesktopEntry(_ string, _ []byte, _ string) error { return nil }
