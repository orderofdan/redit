//go:build unix

package remote

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/output"
)

// The write keeps the file itself: its inode, mode and owner, which sudoedit,
// visudo and vipw depend on.
func TestWriteInPlaceKeepsTheFile(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "old\n")
	//nolint:gosec // G302: a mode other than the default shows the write keeps it.
	if err := os.Chmod(file, 0o640); err != nil {
		t.Fatal(err)
	}
	before := statOf(t, file)
	if err := WriteInPlace(file, []byte("new\n"), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	after := statOf(t, file)
	if after.Ino != before.Ino || after.Mode != before.Mode || after.Uid != before.Uid ||
		after.Gid != before.Gid {
		t.Errorf("the file changed: before %+v, after %+v", before, after)
	}
}

// A file the user cannot write is refused before anything changes, and its
// line names sudoedit.
func TestWriteInPlaceNoPermission(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root can write a read-only file")
	}
	file := writeTestFile(t, "old\n")
	if err := os.Chmod(file, 0o400); err != nil {
		t.Fatal(err)
	}
	copies := filepath.Join(t.TempDir(), "copies")
	err := WriteInPlace(file, []byte("new\n"), copies)
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("error %v, want fs.ErrPermission", err)
	}
	if got := readTestFile(t, file); got != "old\n" {
		t.Errorf("file holds %q, want it untouched", got)
	}
	if _, statErr := os.Stat(copies); statErr == nil {
		t.Error("a copy was kept although nothing was written")
	}
	if got, want := WriteProblem(
		file,
		err,
	), output.NoPermission(file, output.CopyStays); got != want {
		t.Errorf("line %q, want %q", got, want)
	}
}

// A pipe is refused at once, without waiting for a reader, and untouched.
func TestWriteInPlaceRefusesAPipe(t *testing.T) {
	t.Parallel()
	pipe := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skipf("no pipes here: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- WriteInPlace(pipe, []byte("x"), t.TempDir()) }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrNotRegular) {
			t.Errorf("error %v, want ErrNotRegular", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("WriteInPlace waited on the pipe")
	}
}

// The copies folder is made readable only by the user, also when it existed
// with a wider mode, and a link in its place is refused.
func TestPrivateFolder(t *testing.T) {
	t.Parallel()
	wide := filepath.Join(t.TempDir(), "copies")
	//nolint:gosec // G301: a folder too open, which privateFolder must close.
	if err := os.Mkdir(wide, 0o755); err != nil {
		t.Fatal(err)
	}
	kept, err := keepCopy(wide, "hosts", []byte("old\n"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]os.FileMode{wide: 0o700, kept: 0o600} {
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != want {
			t.Errorf("%s: mode %v, want %v", name, info.Mode().Perm(), want)
		}
	}
	if got := readTestFile(t, kept); got != "old\n" {
		t.Errorf("the copy holds %q", got)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	if _, err := keepCopy(link, "hosts", []byte("old\n")); err == nil {
		t.Error("a copy was kept through a link")
	}
}

func statOf(t *testing.T, file string) *syscall.Stat_t {
	t.Helper()
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatal("no Unix file information")
	}
	return st
}
