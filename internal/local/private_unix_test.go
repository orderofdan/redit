//go:build unix

package local

import (
	"os"
	"path/filepath"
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
