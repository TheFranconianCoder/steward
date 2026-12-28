//go:build !linux && !darwin && !windows

// Package autostart manages the per-user login autostart registration.
package autostart

import "errors"

// Apply is unsupported on this platform.
func Apply(_ bool, _ string) error { return errors.New("autostart is not supported on this platform") }
