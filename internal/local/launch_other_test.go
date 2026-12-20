//go:build !windows

package local

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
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
