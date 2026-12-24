//go:build unix

package remote

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// findFallback takes the program REDIT_FALLBACK names, else nano, else vi,
// and never redit itself, through a link of either kind: a setting that
// leads to redit is refused, and a nano that is redit is passed over for vi.
// A redit its own fallback started falls back no further.
func TestFindFallback(t *testing.T) {
	t.Parallel()
	bin := t.TempDir()
	self := filepath.Join(bin, "redit")
	for _, name := range []string{"redit", "vim", "micro"} {
		writeProgram(t, filepath.Join(bin, name))
	}
	if os.Symlink(filepath.Join(bin, "vim"), filepath.Join(bin, "vi")) != nil ||
		os.Symlink(self, filepath.Join(bin, "editor")) != nil ||
		os.Link(self, filepath.Join(bin, "nano-redit")) != nil {
		t.Fatal("cannot make the links")
	}
	// look finds each name as the file it maps to in bin.
	look := func(found map[string]string) func(string) (string, error) {
		return func(name string) (string, error) {
			if file, ok := found[name]; ok {
				return filepath.Join(bin, file), nil
			}
			return "", exec.ErrNotFound
		}
	}
	tests := []struct {
		name, setting string
		again         bool
		found         map[string]string
		want          string
		wantErr       error
	}{
		{
			"the setting",
			"micro",
			false,
			map[string]string{"micro": "micro", "nano": "vim"},
			"micro",
			nil,
		},
		{
			"the setting missing",
			"nano -R",
			false,
			map[string]string{"nano": "vim"},
			"",
			errFallbackMissing,
		},
		{
			"the setting links to redit",
			"editor",
			false,
			map[string]string{"editor": "editor"},
			"",
			errFallbackIsRedit,
		},
		{"nano", "", false, map[string]string{"nano": "vim", "vi": "vi"}, "vim", nil},
		{
			"nano is redit, hard linked",
			"",
			false,
			map[string]string{"nano": "nano-redit", "vi": "vi"},
			"vi",
			nil,
		},
		{"none", "", false, map[string]string{}, "", errNoFallback},
		{
			"started by its own fallback",
			"micro",
			true,
			map[string]string{"micro": "micro"},
			"",
			errFallbackLoop,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			want := ""
			if tt.want != "" {
				want = filepath.Join(bin, tt.want)
			}
			got, err := findFallback(tt.setting, tt.again, look(tt.found), self)
			if got != want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, want, tt.wantErr)
			}
		})
	}
}

// writeProgram writes an empty program.
func writeProgram(t *testing.T, name string) {
	t.Helper()
	//nolint:gosec // G306: a program for the test's PATH.
	if err := os.WriteFile(name, nil, 0o700); err != nil {
		t.Fatal(err)
	}
}

// A program that cannot run is not started, and the line names it once,
// with the reason. The file cannot be run, so the exec fails without
// replacing the test. The call resets redit's signal handling in the test
// process first, which no other test of this package relies on while it runs
// in parallel: TestStopOnSignals is not parallel.
func TestExecProgramFails(t *testing.T) {
	t.Parallel()
	program := filepath.Join(t.TempDir(), "nano")
	if err := os.WriteFile(program, []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := execProgram(program, []string{"hosts"})
	want := "Problem: redit-local did not answer, and the fallback editor " + program +
		" did not start: permission denied. " +
		"Set REDIT_FALLBACK to the name or path of a terminal editor that runs here, without arguments."
	if got := output.FallbackNotStarted(program, err, false); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
