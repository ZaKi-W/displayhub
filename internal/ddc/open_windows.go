//go:build windows

package ddc

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	modUser32 = syscall.NewLazyDLL("user32.dll")
	modDxva2  = syscall.NewLazyDLL("dxva2.dll")

	procEnumDisplayMonitors                     = modUser32.NewProc("EnumDisplayMonitors")
	procGetNumberOfPhysicalMonitorsFromHMONITOR = modDxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	procGetPhysicalMonitorsFromHMONITOR         = modDxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	procDestroyPhysicalMonitors                 = modDxva2.NewProc("DestroyPhysicalMonitors")
	procGetCapabilitiesStringLength             = modDxva2.NewProc("GetCapabilitiesStringLength")
	procCapabilitiesRequestAndCapabilitiesReply = modDxva2.NewProc("CapabilitiesRequestAndCapabilitiesReply")
	procSetVCPFeature                           = modDxva2.NewProc("SetVCPFeature")
)

// physicalMonitor mirrors PHYSICAL_MONITOR from lowlevelmonitorconfigurationapi.h.
type physicalMonitor struct {
	hPhysicalMonitor uintptr
	szDescription    [128]uint16
}

// collectBatches enumerates every physical monitor, grouped per HMONITOR so
// that DestroyPhysicalMonitors can be called on each original array.
func collectBatches() [][]physicalMonitor {
	var batches [][]physicalMonitor
	cb := syscall.NewCallback(func(hMonitor, hdc, lprc, data uintptr) uintptr {
		var n uint32
		r, _, _ := procGetNumberOfPhysicalMonitorsFromHMONITOR.Call(hMonitor, uintptr(unsafe.Pointer(&n)))
		if r == 0 || n == 0 {
			return 1
		}
		arr := make([]physicalMonitor, n)
		r, _, _ = procGetPhysicalMonitorsFromHMONITOR.Call(hMonitor, uintptr(n), uintptr(unsafe.Pointer(&arr[0])))
		if r == 0 {
			return 1
		}
		batches = append(batches, arr)
		return 1
	})
	procEnumDisplayMonitors.Call(0, 0, cb, 0)
	return batches
}

// winBackend keeps the physical monitor handles alive for the process lifetime.
type winBackend struct {
	batches [][]physicalMonitor
	h       uintptr
	cands   []uint16
}

// Open initialises the Windows DDC backend.
//
// Note: the handle returned by GetPhysicalMonitorsFromHMONITOR is an opaque
// driver value and may legitimately be 0 on some systems, so reachability is
// tracked by a flag instead of comparing the handle with zero.
func Open(opt Options) (Backend, error) {
	b := &winBackend{batches: collectBatches()}

	total := 0
	for _, batch := range b.batches {
		total += len(batch)
	}
	if total == 0 {
		return nil, fmt.Errorf("no physical monitors found")
	}
	idx := opt.MonitorIndex
	if idx < 0 || idx >= total {
		idx = 0
	}
	pos := idx
	found := false
	for _, batch := range b.batches {
		if pos < len(batch) {
			b.h = batch[pos].hPhysicalMonitor
			found = true
			break
		}
		pos -= len(batch)
	}
	if !found {
		return nil, fmt.Errorf("monitor index %d out of range", idx)
	}
	if caps, err := capabilitiesString(b.h); err == nil {
		b.cands = parseInputCandidates(caps)
	}
	return b, nil
}

func capabilitiesString(h uintptr) (string, error) {
	var n uint32
	r, _, err := procGetCapabilitiesStringLength.Call(h, uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return "", fmt.Errorf("GetCapabilitiesStringLength: %w", err)
	}
	if n == 0 {
		return "", nil
	}
	buf := make([]byte, n+1)
	r, _, err = procCapabilitiesRequestAndCapabilitiesReply.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(n))
	if r == 0 {
		return "", fmt.Errorf("CapabilitiesRequestAndCapabilitiesReply: %w", err)
	}
	if i := bytes.IndexByte(buf, 0); i >= 0 {
		buf = buf[:i]
	}
	return string(buf), nil
}

// parseInputCandidates extracts the values inside the "60(...)" entry of the
// vcp(...) capability list, e.g. "vcp(... 60( 11 12 0F) ...)".
func parseInputCandidates(caps string) []uint16 {
	for from := 0; from < len(caps); {
		i := strings.Index(caps[from:], "60(")
		if i < 0 {
			return nil
		}
		pos := from + i
		if pos > 0 && isHexDigit(caps[pos-1]) {
			from = pos + 3
			continue
		}
		end := strings.IndexByte(caps[pos+3:], ')')
		if end < 0 {
			return nil
		}
		var out []uint16
		for _, tok := range strings.Fields(caps[pos+3 : pos+3+end]) {
			if v, err := strconv.ParseUint(tok, 16, 16); err == nil {
				out = append(out, uint16(v))
			}
		}
		if len(out) > 0 {
			return out
		}
		from = pos + 3 + end + 1
	}
	return nil
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func (b *winBackend) Candidates() []uint16 {
	out := make([]uint16, len(b.cands))
	copy(out, b.cands)
	return out
}

func (b *winBackend) SetInput(value uint16) error {
	r, _, err := procSetVCPFeature.Call(b.h, uintptr(0x60), uintptr(value))
	if r == 0 {
		return fmt.Errorf("SetVCPFeature(0x60=0x%02x): %w", value, err)
	}
	return nil
}

func (b *winBackend) Close() {
	for _, batch := range b.batches {
		if len(batch) == 0 {
			continue
		}
		procDestroyPhysicalMonitors.Call(uintptr(len(batch)), uintptr(unsafe.Pointer(&batch[0])))
	}
	b.batches = nil
	b.h = 0
}
