package ddc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDarwinSetInputCommandArguments(t *testing.T) {
	output := filepath.Join(t.TempDir(), "args")
	t.Setenv("DISPLAYHUB_TEST_ARGS", output)
	backend, err := Open(Options{
		CmdTemplate: `printf '%s %s' {value} {value_hex} > "$DISPLAYHUB_TEST_ARGS"`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := backend.SetInput(0x0f); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "15 0x0f" {
		t.Fatalf("command arguments = %q, want %q", got, "15 0x0f")
	}
}
