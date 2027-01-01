//go:build darwin

package ddc

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// darwinBackend shells out to m1ddc, which talks to the Apple Silicon DDC/CI
// path (IOAVService). The command template is configurable so that different
// m1ddc builds can be accommodated without a rebuild.
type darwinBackend struct {
	template string
}

// Open initialises the macOS DDC backend.
func Open(opt Options) (Backend, error) {
	tpl := strings.TrimSpace(opt.CmdTemplate)
	if tpl == "" {
		return nil, fmt.Errorf("mac_ddc_cmd is empty")
	}
	return &darwinBackend{template: tpl}, nil
}

// Candidates returns the usual VESA input codes for the built-in DP link.
func (b *darwinBackend) Candidates() []uint16 {
	return []uint16{0x0F, 0x11, 0x12}
}

func (b *darwinBackend) SetInput(value uint16) error {
	// m1ddc parses numeric arguments with atoi, so a hex prefix becomes zero.
	cmdline := strings.NewReplacer(
		"{value}", strconv.FormatUint(uint64(value), 10),
		"{value_hex}", fmt.Sprintf("0x%02x", value),
	).Replace(b.template)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/bin/sh", "-c", cmdline).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%s: %w: %s", cmdline, err, msg)
		}
		return fmt.Errorf("%s: %w", cmdline, err)
	}
	return nil
}

func (b *darwinBackend) Close() {}
