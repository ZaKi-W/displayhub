//go:build !windows && !darwin

package ddc

import "errors"

// Open is not supported on this platform.
func Open(Options) (Backend, error) {
	return nil, errors.New("ddc: unsupported platform")
}
