//go:build !windows && !darwin

package autostart

import "errors"

// Enabled is unsupported on this platform.
func Enabled() bool { return false }

// Set is unsupported on this platform.
func Set(bool) error { return errors.New("autostart: unsupported platform") }
