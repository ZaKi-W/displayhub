package config

import "testing"

func TestParseInput(t *testing.T) {
	cases := map[string]uint16{"0x0f": 0x0f, "0x11": 0x11, "15": 15, " 0X12 ": 0x12}
	for in, want := range cases {
		got, err := ParseInput(in)
		if err != nil || got != want {
			t.Errorf("ParseInput(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "xyz", "0x10000", "-1"} {
		if _, err := ParseInput(bad); err == nil {
			t.Errorf("ParseInput(%q) should fail", bad)
		}
	}
}

func TestParseNormalizes(t *testing.T) {
	cfg, err := parse([]byte(`{"self_input":"0X0F","listen":""}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SelfInput != "0x0f" {
		t.Errorf("SelfInput = %q, want 0x0f", cfg.SelfInput)
	}
	if cfg.OtherInput != Default().OtherInput {
		t.Errorf("OtherInput = %q, want platform default %q", cfg.OtherInput, Default().OtherInput)
	}
	if cfg.Listen != DefaultListen {
		t.Errorf("Listen = %q, want default", cfg.Listen)
	}
	if cfg.Hotkey != DefaultHotkey {
		t.Errorf("Hotkey = %q, want default", cfg.Hotkey)
	}
}

func TestParseRejectsBrokenJSON(t *testing.T) {
	if _, err := parse([]byte(`{nope`)); err == nil {
		t.Fatal("expected error")
	}
}
