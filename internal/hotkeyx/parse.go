// Package hotkeyx parses human-friendly hotkey strings into the
// golang.design/x/hotkey representation.
package hotkeyx

import (
	"fmt"
	"strings"

	"golang.design/x/hotkey"
)

var keyNames = func() map[string]hotkey.Key {
	m := map[string]hotkey.Key{
		"A": hotkey.KeyA, "B": hotkey.KeyB, "C": hotkey.KeyC, "D": hotkey.KeyD,
		"E": hotkey.KeyE, "F": hotkey.KeyF, "G": hotkey.KeyG, "H": hotkey.KeyH,
		"I": hotkey.KeyI, "J": hotkey.KeyJ, "K": hotkey.KeyK, "L": hotkey.KeyL,
		"M": hotkey.KeyM, "N": hotkey.KeyN, "O": hotkey.KeyO, "P": hotkey.KeyP,
		"Q": hotkey.KeyQ, "R": hotkey.KeyR, "S": hotkey.KeyS, "T": hotkey.KeyT,
		"U": hotkey.KeyU, "V": hotkey.KeyV, "W": hotkey.KeyW, "X": hotkey.KeyX,
		"Y": hotkey.KeyY, "Z": hotkey.KeyZ,
		"0": hotkey.Key0, "1": hotkey.Key1, "2": hotkey.Key2, "3": hotkey.Key3,
		"4": hotkey.Key4, "5": hotkey.Key5, "6": hotkey.Key6, "7": hotkey.Key7,
		"8": hotkey.Key8, "9": hotkey.Key9,
		"SPACE":  hotkey.KeySpace,
		"ENTER":  hotkey.KeyReturn,
		"RETURN": hotkey.KeyReturn,
		"TAB":    hotkey.KeyTab,
		"ESC":    hotkey.KeyEscape,
		"ESCAPE": hotkey.KeyEscape,
		"DELETE": hotkey.KeyDelete,
		"F1":     hotkey.KeyF1, "F2": hotkey.KeyF2, "F3": hotkey.KeyF3, "F4": hotkey.KeyF4,
		"F5": hotkey.KeyF5, "F6": hotkey.KeyF6, "F7": hotkey.KeyF7, "F8": hotkey.KeyF8,
		"F9": hotkey.KeyF9, "F10": hotkey.KeyF10, "F11": hotkey.KeyF11, "F12": hotkey.KeyF12,
	}
	return m
}()

// Parse turns strings like "Ctrl+Alt+M", "Ctrl+Shift+F9" or "Cmd+Option+M"
// into modifiers and a key. At least one modifier is required.
func Parse(s string) ([]hotkey.Modifier, hotkey.Key, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, 0, fmt.Errorf("empty hotkey")
	}
	parts := strings.Split(s, "+")
	var mods []hotkey.Modifier
	seen := map[hotkey.Modifier]bool{}
	for i := 0; i < len(parts)-1; i++ {
		tok := strings.ToLower(strings.TrimSpace(parts[i]))
		if tok == "" {
			return nil, 0, fmt.Errorf("invalid hotkey %q", s)
		}
		m, ok := modifierFor(tok)
		if !ok {
			return nil, 0, fmt.Errorf("unknown modifier %q in %q", tok, s)
		}
		if !seen[m] {
			seen[m] = true
			mods = append(mods, m)
		}
	}
	if len(mods) == 0 {
		return nil, 0, fmt.Errorf("hotkey %q needs at least one modifier (Ctrl/Alt/Shift/Cmd/Win)", s)
	}
	keyTok := strings.ToUpper(strings.TrimSpace(parts[len(parts)-1]))
	key, ok := keyNames[keyTok]
	if !ok {
		return nil, 0, fmt.Errorf("unknown key %q in %q", keyTok, s)
	}
	return mods, key, nil
}
