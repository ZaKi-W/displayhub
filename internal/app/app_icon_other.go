//go:build !windows && !darwin

package app

func appIcon() []byte { return nil }
