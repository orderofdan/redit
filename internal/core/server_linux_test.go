package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
		if got := probePart(t, copyKindScript(path)); got != "rootcopykind="+want {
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
		if got := probePart(t, folderOpenScript(tt.dirs)); got != "rootcopydir="+tt.want {
			t.Errorf("%v: %q; want %s", tt.dirs, got, tt.want)
		}
	}
}

// The probe's part on setup's sshd drop-in, run in sh: here the folder is
// either missing or has no drop-in, so it says no or unknown, and it names
// the user and whether sudo is there.
func TestUnlinkProbe(t *testing.T) {
	t.Parallel()
	got := probePart(t, unlinkProbe)
	if !regexp.MustCompile(`^user=\S+\nunlink=(yes|no|unknown)\nsudo=(yes|no)$`).MatchString(got) {
		t.Errorf("printed %q", got)
	}
}
