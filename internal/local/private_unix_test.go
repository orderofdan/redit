//go:build unix

package local

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A session folder and its files are readable only by their owner, whatever
// the umask.
func TestSessionIsPrivateOnUnix(t *testing.T) {
	old := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(old) })
	s := newSession(t, "/etc/hosts")
	if err := s.Write(0, []byte("x")); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]os.FileMode{s.Dir: 0o700, s.Files[0]: 0o600} {
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != want {
			t.Errorf("%s has mode %v, want %v", name, info.Mode().Perm(), want)
		}
	}
	if err := makePrivateDir(s.Dir); err == nil {
		t.Error("an existing folder was made again")
	}
}

// A folder that cannot be removed does not stop the cleanup of the others.
func TestRemoveOldGoesOn(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root removes anything")
	}
	root := t.TempDir()
	stuck := filepath.Join(root, "20261101-120000-aaaaaaaa", "1")
	gone := filepath.Join(root, "20261102-120000-bbbbbbbb")
	for _, dir := range []string{stuck, gone} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(stuck, "hosts"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: a folder whose file cannot be removed.
	if err := os.Chmod(stuck, 0o500); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: lets the test folder go.
	t.Cleanup(func() { _ = os.Chmod(stuck, 0o700) })
	if err := RemoveOld(root, time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("no problem was reported")
	}
	if _, err := os.Stat(gone); err == nil {
		t.Error("the removable folder was kept")
	}
}

// The key setup makes is readable by the user alone, whatever the umask, and
// an existing key is never replaced.
func TestCreateKeyIsPrivateOnUnix(t *testing.T) {
	old := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(old) })
	file := filepath.Join(t.TempDir(), "redit", "key")
	key, err := CreateKey(file)
	if err != nil {
		t.Fatal(err)
	}
	if info, statErr := os.Stat(file); statErr != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the key: %v, %v", info, statErr)
	}
	if read, readErr := ReadKey(file); readErr != nil || !bytes.Equal(read, key) {
		t.Errorf("read back %x, %v", read, readErr)
	}
	if _, err = CreateKey(file); err == nil {
		t.Error("an existing key was replaced")
	}
}

// The log is made readable by its owner alone, whatever the umask.
func TestLogIsPrivateOnUnix(t *testing.T) {
	old := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(old) })
	file := filepath.Join(t.TempDir(), "redit", "redit-local.log")
	if err := appendLog(file, []byte("Ready.\n")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the log: %v, %v", info, err)
	}
}

// shareWithOthers lets everyone read the file.
func shareWithOthers(t *testing.T, file string) {
	t.Helper()
	//nolint:gosec // G302: a key others can read, as the test needs.
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
}

// redit-local sessions and servers say a folder they cannot list, rather
// than that none is kept (RD-70, RD-99).
func TestFolderNotListed(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads anything")
	}
	root := t.TempDir()
	//nolint:gosec // G302: a folder that cannot be listed.
	if err := os.Chmod(root, 0o300); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: lets the test folder go.
	t.Cleanup(func() { _ = os.Chmod(root, 0o700) })
	sessions, out, errs := sessionsFor(t, root, "", "")
	if status := sessions.run(t.Context(), nil); status != exitFailed ||
		!strings.HasPrefix(errs.String(), "Problem: redit-local could not list "+root+" (") {
		t.Errorf("sessions: status %d, said %q, %q", status, out, errs)
	}
	servers, out, errs := serversFor(t, root, "")
	if status := servers.run(t.Context(), nil); status != exitFailed ||
		!strings.HasPrefix(errs.String(), "Problem: redit-local could not list "+root+" (") {
		t.Errorf("servers: status %d, said %q, %q", status, out, errs)
	}
}

// A session whose folder cannot note that it was opened again is not opened,
// so the cleanup cannot remove copies being recovered (RD-73).
func TestSessionsOpenNotMarked(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root writes anything")
	}
	root, made := keptFixture(t)
	//nolint:gosec // G302: a folder that cannot be written.
	if err := os.Chmod(made[1].Dir, 0o500); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: lets the test folder go.
	t.Cleanup(func() { _ = os.Chmod(made[1].Dir, 0o700) })
	// An editor named, which the test never reaches, as Linux may have no
	// system editor to fall back on.
	settings := filepath.Join(t.TempDir(), "settings.toml")
	writeFiles(t, map[string]string{settings: "editor_command = ['/bin/false']\n"})
	c, out, errs := sessionsFor(t, root, settings, "")
	prefix := "Problem: session 2 was not opened, because redit-local could not write in " + made[1].Dir + ": "
	if status := c.run(t.Context(), []string{"open", "2"}); status != exitFailed ||
		!strings.HasPrefix(errs.String(), prefix) || out.Len() != 0 {
		t.Errorf("status %d, said %q, %q", status, out, errs)
	}
}

// openFilesRefuseRemoval says whether removing a file fails while another
// process has it open: these systems remove a file another process has open (RD-86).
const openFilesRefuseRemoval = false
