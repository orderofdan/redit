package local

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/orderofdan/redit/internal/output"
)

// The redit for a server's processor comes from the embedded folder; a
// redit-local built without it, or a processor redit is not built for, gets
// its own line.
func TestReditFor(t *testing.T) {
	t.Parallel()
	built := fstest.MapFS{
		"dist/README.md":         {Data: []byte("x")},
		"dist/redit-linux-amd64": {Data: []byte("amd64 program")},
		"dist/redit-linux-arm64": {Data: []byte("arm64 program")},
	}
	for machine, want := range map[string]string{"x86_64": "amd64 program", "aarch64": "arm64 program"} {
		if got, err := reditFor(built, machine); err != nil || string(got) != want {
			t.Errorf("%s: %q, %v", machine, got, err)
		}
	}
	plain := fstest.MapFS{"dist/README.md": {Data: []byte("x")}}
	_, err := reditFor(plain, "x86_64")
	if !errors.Is(err, ErrNoRedit) || ReditProblem("web1", err) != output.NoReditBuilt() {
		t.Errorf("built without redit: %v", err)
	}
	_, err = reditFor(built, "armv7l")
	if machine, ok := errors.AsType[*MachineError](err); !ok || machine.Machine != "armv7l" {
		t.Fatalf("armv7l: %v", err)
	}
	if got, want := ReditProblem(
		"web1",
		err,
	), output.MachineNotSupported(
		"web1",
		"armv7l",
	); got != want {
		t.Errorf("problem %q, want %q", got, want)
	}
	if got, want := ReditProblem(
		"web1",
		errors.New("bad file"),
	), output.ReditNotRead(
		errors.New("bad file"),
	); got != want {
		t.Errorf("problem %q, want %q", got, want)
	}
	if _, err := ReditFor("armv7l"); err == nil {
		t.Error("the embedded folder gave a redit for armv7l")
	}
}
