//go:build darwin

package hotkeyx

import "golang.design/x/hotkey"

func modifierFor(tok string) (hotkey.Modifier, bool) {
	switch tok {
	case "ctrl", "control":
		return hotkey.ModCtrl, true
	case "alt", "option", "opt":
		return hotkey.ModOption, true
	case "shift":
		return hotkey.ModShift, true
	case "cmd", "command", "super":
		return hotkey.ModCmd, true
	}
	return 0, false
}
