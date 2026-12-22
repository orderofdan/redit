//go:build !windows

package local

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/output"
)

// processSession is the fake editor's session.
func processSession() int {
	sid, err := unix.Getsid(0)
	if err != nil {
		return -1
	}
	return sid
}

// The editor runs in a session of its own, so Ctrl+C in redit-local's
// terminal, or closing it, does not reach the editor.
func TestStartDetached(t *testing.T) {
	out := startFake(t, EditorRule{}, []string{"x"}, false)
	session := out + ".session"
	got, err := os.ReadFile(session) //nolint:gosec // G304: a file in the test's temporary folder.
	if err != nil {
		t.Fatal(err)
	}
	sid, err := strconv.Atoi(string(got))
	if err != nil || sid <= 0 {
		t.Fatalf("the fake editor's session is %q: %v", got, err)
	}
	if sid == processSession() {
		t.Errorf("the editor shares redit-local's session %d", sid)
	}
}

// A program that is there but fails to start, such as a script whose
// interpreter is missing, is not reported as missing.
func TestStartFails(t *testing.T) {
	t.Parallel()
	script := filepath.Join(t.TempDir(), "ed")
	//nolint:gosec // G306: a program.
	if err := os.WriteFile(script, []byte("#!/nonexistent/interpreter\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := EditorRule{Display: "ed", Program: script}.Start([]string{"x"}, false)
	launchErr, ok := errors.AsType[*LaunchError](err)
	if !ok || launchErr.NotFound {
		t.Fatalf("error %v, want a LaunchError for a program that is there", err)
	}
	if got, want := launchErr.Problem(
		"s.toml",
	), output.EditorNotStarted(
		"ed",
		script,
		"s.toml",
		errors.Unwrap(err),
	); got != want {
		t.Errorf("problem %q, want %q", got, want)
	}
}

func TestProgramName(t *testing.T) {
	t.Parallel()
	for program, want := range map[string]string{"/usr/bin/gedit": "gedit", "org.gnome.TextEditor": "org.gnome.TextEditor", "python3.12": "python3.12"} {
		if got := programName(program); got != want {
			t.Errorf("programName(%q) = %q, want %q", program, got, want)
		}
	}
}

// A plain file no one may run, given as the editor, says so with the command
// that makes it runnable; one that only its group may run says permission
// denied, since chmod +x is not what it needs.
func TestLocateNotRunnable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file, group := filepath.Join(dir, "editor"), filepath.Join(dir, "group-only")
	for name, mode := range map[string]os.FileMode{file: 0o600, group: 0o610} {
		if err := os.WriteFile(name, []byte("#!/bin/sh\n"), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(name, mode); err != nil { // the umask may have taken bits
			t.Fatal(err)
		}
	}
	_, err := EditorRule{Display: "Edit", Program: file}.Locate()
	if launchErr, ok := errors.AsType[*LaunchError](err); !ok ||
		launchErr.Problem("s.toml") != output.EditorNotRunnable(file, "s.toml") {
		t.Errorf("a file that may not run: %v", err)
	}
	// One its group may run, but not its owner: chmod +x is not the answer.
	_, err = EditorRule{Display: "Edit", Program: group}.Locate()
	if launchErr, ok := errors.AsType[*LaunchError](err); !ok || errors.Is(err, errNotRunnable) ||
		!strings.Contains(launchErr.Problem("s.toml"), "permission denied") {
		t.Errorf("a file only its group may run: %v", err)
	}
}
