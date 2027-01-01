// Package ddc controls monitor input sources through DDC/CI (VCP 0x60).
package ddc

// Options configures backend selection.
type Options struct {
	// MonitorIndex selects which physical monitor to drive (0-based).
	MonitorIndex int
	// CmdTemplate is the macOS-only shell template with {value} replaced by a decimal input code.
	CmdTemplate string
}

// Backend is the platform display-control surface.
type Backend interface {
	// Candidates returns the input source values reported by the monitor,
	// or nil when unknown (e.g. macOS).
	Candidates() []uint16
	// SetInput switches the monitor to the given VCP 0x60 value.
	SetInput(value uint16) error
	// Close releases any OS handles.
	Close()
}

// Disabled is a Backend that fails every operation with a fixed error.
// It lets the UI keep running when hardware init failed.
type Disabled struct{ Err error }

func (d *Disabled) Candidates() []uint16  { return nil }
func (d *Disabled) SetInput(uint16) error { return d.Err }
func (d *Disabled) Close()                {}
