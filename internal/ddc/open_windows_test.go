//go:build windows

package ddc

import (
	"reflect"
	"testing"
)

func TestParseInputCandidates(t *testing.T) {
	caps := "(prot(monitor)type(lcd)vcp(02 04 05 08 10 12 14(05 08 0B 0C) 16 18 1A 52 60( 11 12 0F) AC AE B2 B6 C6 C8 C9 D6(01 04 05) DC(00 02 03 05 ) DF FD)mccs_ver(2.1)mswhql(1))"
	got := parseInputCandidates(caps)
	want := []uint16{0x11, 0x12, 0x0f}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}

	if got := parseInputCandidates("(vcp(160(01 02) 10 60(0F)))"); !reflect.DeepEqual(got, []uint16{0x0f}) {
		t.Fatalf("false-positive scan: got %#v", got)
	}
	if got := parseInputCandidates("(vcp(10 12))"); got != nil {
		t.Fatalf("expected nil, got %#v", got)
	}
}
