package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"testing"
)

// asRedit makes the test binary run main, as the redit program would.
const asRedit = "REDIT_TEST_AS_REDIT"

func TestMain(m *testing.M) {
	if os.Getenv(asRedit) != "" {
		main()
	}
	os.Exit(m.Run())
}

// redit --version runs the test binary as redit, so the exit status and the
// lines are the ones a user sees. On a server system main reaches
// internal/remote, whose tests cover the editing; elsewhere it says redit
// runs on servers only, whatever the arguments.
func TestRunAsRedit(t *testing.T) {
	t.Parallel()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G204: the test binary itself, from os.Executable.
	cmd := exec.CommandContext(t.Context(), self, "--version")
	cmd.Env = append(os.Environ(), asRedit+"=1")
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	err = cmd.Run()
	status := 0
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		status = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	wantStatus, wantOut, wantErrs := wantVersion()
	if status != wantStatus || out.String() != wantOut || errs.String() != wantErrs {
		t.Errorf("redit --version: status %d, out %q, errors %q; want %d, %q, %q",
			status, out.String(), errs.String(), wantStatus, wantOut, wantErrs)
	}
}
