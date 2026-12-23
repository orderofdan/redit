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
	built := fstest.MapFS{"dist/README.md": {Data: []byte("x")}}
	for _, goos := range []string{"linux", "darwin", "freebsd"} {
		for _, arch := range []string{"amd64", "arm64"} {
			built["dist/redit-"+goos+"-"+arch] = &fstest.MapFile{Data: []byte(goos + " " + arch)}
		}
	}
	for _, tt := range []struct{ system, machine, want string }{
		{"Linux", "x86_64", "linux amd64"},
		{"Linux", "aarch64", "linux arm64"},
		{"Darwin", "arm64", "darwin arm64"},
		{"Darwin", "x86_64", "darwin amd64"},
		{"FreeBSD", "amd64", "freebsd amd64"},
	} {
		if got, err := reditFor(
			built,
			tt.system,
			tt.machine,
		); err != nil ||
			string(got) != tt.want {
			t.Errorf("%s %s: %q, %v", tt.system, tt.machine, got, err)
		}
	}
	plain := fstest.MapFS{"dist/README.md": {Data: []byte("x")}}
	_, err := reditFor(plain, "Linux", "x86_64")
	if !errors.Is(err, ErrNoRedit) || ReditProblem("web1", err) != output.NoReditBuilt() {
		t.Errorf("built without redit: %v", err)
	}
	_, err = reditFor(built, "Linux", "armv7l")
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
	if _, err := ReditFor("Linux", "armv7l"); err == nil {
		t.Error("the embedded folder gave a redit for armv7l")
	}
}
