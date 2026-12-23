//go:build linux || darwin || freebsd

package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The probe's part on what a copy is, run in sh against files of each kind:
// none, a link (also one that leads nowhere), the test user's own file, a
// file root owns alone, and one root owns that others may write.
func TestCopyKindScript(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mine := filepath.Join(dir, "mine")
	if err := os.WriteFile(mine, []byte("redit"), 0o600); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{"link": mine, "dangling": filepath.Join(dir, "gone")} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	tests := map[string]string{
		filepath.Join(dir, "none"):     CopyNone,
		filepath.Join(dir, "link"):     CopyLink,
		filepath.Join(dir, "dangling"): CopyLink,
		mine:                           CopyNotRoot,
		"/etc/passwd":                  CopyRoot, // root's, 0644, never a link (/usr/bin/env is one on some systems)
		"/dev/null":                    CopyOpen, // root's, 0666
	}
	if os.Getuid() == 0 {
		delete(tests, mine) // root owns it then
	}
	for path, want := range tests {
		if got := probePart(t, shellFunctions+copyKindScript(path)); got != "rootcopykind="+want {
			t.Errorf("%s: %q; want %s", path, got, want)
		}
	}
}

// probePart runs a part of the probe in sh and gives what it printed.
func probePart(t *testing.T, script string) string {
	t.Helper()
	//nolint:gosec // G204: the probe's own script, for the test's own files.
	out, err := exec.CommandContext(t.Context(), "sh", "-c", script).Output()
	if err != nil {
		t.Errorf("sh: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// The probe's part on the copy's folders, run in sh: it names the first
// that someone other than root may write, following a link to the folder it
// is, or root when there is none.
func TestFolderOpenScript(t *testing.T) {
	t.Parallel()
	mine := t.TempDir()
	toEtc := filepath.Join(t.TempDir(), "etc")
	if err := os.Symlink("/etc", toEtc); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		dirs []string
		want string
	}{
		{[]string{"/etc", "/"}, "root"},
		{[]string{toEtc}, "root"}, // the link itself is 777, the folder it leads to is not
		{[]string{"/etc", "/tmp", "/"}, "/tmp"},
		{[]string{mine, "/tmp"}, mine}, // the first open one
	}
	if os.Getuid() == 0 {
		tests = tests[:3] // root owns mine then
	}
	for _, tt := range tests {
		if got := probePart(
			t,
			shellFunctions+folderOpenScript(tt.dirs),
		); got != "rootcopydir="+tt.want {
			t.Errorf("%v: %q; want %s", tt.dirs, got, tt.want)
		}
	}
}

// The probe's part on setup's sshd drop-in, run in sh: it names the user and
// says whether sudo is there; in a folder of drop-ins it says yes for the
// user's own file, or the earlier shared file or sshd's main file whose
// Match line is exactly the user's, read as plain text, and no for another
// user's files or none.
func TestUnlinkProbe(t *testing.T) {
	t.Parallel()
	got := probePart(t, unlinkProbe)
	if !regexp.MustCompile(`^user=\S+\nunlink=(yes|no|unknown)\nsudo=(yes|no)$`).MatchString(got) {
		t.Errorf("printed %q", got)
	}
	me := strings.TrimPrefix(strings.SplitN(got, "\n", 2)[0], "user=")
	for name, files := range map[string]map[string]string{
		"yes, the user's own":               {"90-redit-" + me + ".conf": ""},
		"yes, the earlier one for the user": {"90-redit.conf": "Match User " + me + "\n"},
		"no, another user's": {
			"90-redit-someone-else.conf": "", "90-redit.conf": "Match User someone-else\n",
		},
		"no, a name that only begins the same": {"90-redit.conf": "Match User " + me + "x\n"},
		"no, a pattern":                        {"90-redit.conf": "Match User " + me[:len(me)-1] + ".\n"},
		"no, none":                             {},
	} {
		dir := t.TempDir()
		for file, text := range files {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		want, _, _ := strings.Cut(name, ",")
		if got := probePart(
			t,
			unlinkProbeIn(dir, filepath.Join(dir, "sshd_config")),
		); !strings.Contains(
			got,
			"\nunlink="+want+"\n",
		) {
			t.Errorf("%s: printed %q", name, got)
		}
	}
}

// The probe and the install script's shell functions work with the system's
// own tools, GNU's on Linux and the BSDs' on macOS and FreeBSD (RD-52): a
// file's mode and owner, through a link with -L, its SHA-256 as Sum gives it,
// and base64 decoded.
func TestShellFunctions(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, []byte("redit\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: a mode the umask would not give, which the test reads back.
	if err := os.Chmod(file, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, filepath.Join(dir, "l")); err != nil {
		t.Fatal(err)
	}
	q := ShellQuote
	got := probePart(
		t,
		shellFunctions+"mode "+q(file)+"; owner "+q(file)+"; mode -L "+q(filepath.Join(dir, "l"))+
			"; sum "+q(file)+"; printf cmVkaXQ= | decode64; echo",
	)
	want := strings.Join(
		[]string{"640", strconv.Itoa(os.Getuid()), "640", Sum([]byte("redit\n")), "redit"},
		"\n",
	)
	if got != want {
		t.Errorf("printed %q\nwant %q", got, want)
	}
}
