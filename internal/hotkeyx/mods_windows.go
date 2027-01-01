//go:build windows

package hotkeyx

import "golang.design/x/hotkey"

func modifierFor(tok string) (hotkey.Modifier, bool) {
	switch tok {
	case "ctrl", "control":
		return hotkey.ModCtrl, true
	case "alt", "option", "opt":
		return hotkey.ModAlt, true
	case "shift":
		return hotkey.ModShift, true
	case "win", "super":
		return hotkey.ModWin, true
	}
	return 0, false
}
