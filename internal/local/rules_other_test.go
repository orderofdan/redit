//go:build !windows

package local

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// On macOS and Linux, VS Code's rule runs its code command with --wait and
// --new-window, starts at a line with --goto, and waits for the files' tabs
// (RD-51).
func TestVSCodeRuleHere(t *testing.T) {
	t.Parallel()
	vscode := Rule("vscode")
	if vscode == nil {
		t.Fatal("no vscode rule")
	}
	if vscode.Display != "Visual Studio Code" || vscode.exe != "code" || !vscode.waits ||
		vscode.gotoArg != "--goto" ||
		!slices.Equal(vscode.Args, []string{"--wait", "--new-window"}) ||
		len(vscode.places) == 0 {
		t.Errorf("vscode: %+v", vscode)
	}
	if names := RuleNames(); !slices.Equal(names, []string{"vscode"}) {
		t.Errorf("rule names %q", names)
	}
}

// A rule's program is found on PATH by its name, as a shell would.
func TestListedPrograms(t *testing.T) {
	dir := t.TempDir()
	code := filepath.Join(dir, "code")
	//nolint:gosec // G306: a program must be runnable.
	if err := os.WriteFile(code, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if got := listedPrograms("code"); !slices.Equal(got, []string{code}) {
		t.Errorf("found %q, want %s", got, code)
	}
	if got := listedPrograms("no-such-editor"); got != nil {
		t.Errorf("found %q for a program that is not there", got)
	}
}
