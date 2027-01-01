package hotkeyx

import "testing"

func TestParseOK(t *testing.T) {
	for _, c := range []string{"Ctrl+Alt+M", "ctrl + shift + f9", "Ctrl+Alt+0", "Alt+Space", "Ctrl+Shift+F12"} {
		mods, _, err := Parse(c)
		if err != nil {
			t.Errorf("Parse(%q): %v", c, err)
			continue
		}
		if len(mods) == 0 {
			t.Errorf("Parse(%q): no modifiers parsed", c)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, c := range []string{"", "M", "Ctrl+", "Ctrl+Alt+Nope", "Hyper+M", "Ctrl+Alt+Ctrl"} {
		if _, _, err := Parse(c); err == nil {
			t.Errorf("Parse(%q): want error", c)
		}
	}
}
