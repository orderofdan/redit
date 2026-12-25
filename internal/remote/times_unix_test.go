//go:build linux || darwin || freebsd

package remote

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// The rollback gives the modification time back to the nanosecond, leaving
// the access time, and never to another file put at the name: on Linux and
// FreeBSD through the open file, which then gets its time back wherever it
// was moved; on macOS by name, only while the name leads to the open file,
// so the moved file keeps its time (RD-103).
func TestRestoreTimeByDescriptor(t *testing.T) {
	t.Parallel()
	modified := time.Date(2020, 1, 2, 3, 4, 5, 123456789, time.UTC)
	accessed := time.Date(2021, 6, 7, 8, 9, 10, 0, time.UTC)
	other := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	dir := t.TempDir()
	file := filepath.Join(dir, "hosts")
	open := func() *os.File {
		writeDated(t, file, "new\n", time.Now())
		if err := os.Chtimes(file, accessed, time.Now()); err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(file, os.O_RDWR, 0) //nolint:gosec // G304: the test's own file.
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f
	}
	f := open()
	if err := (&pending{file: file, f: f, modified: modified}).restoreTime(); err != nil {
		t.Fatal(err)
	}
	checkTimes(t, file, modified, accessed)
	f = open()
	moved := filepath.Join(dir, "hosts.moved")
	if err := os.Rename(file, moved); err != nil {
		t.Fatal(err)
	}
	writeDated(t, file, "theirs\n", other)
	_ = (&pending{file: file, f: f, modified: modified}).restoreTime() // fails on macOS, which is the point
	checkTimes(t, file, other, time.Time{})
	if throughDescriptor {
		checkTimes(t, moved, modified, accessed)
	} else {
		checkTimes(t, moved, time.Time{}, accessed)
	}
}

// checkTimes checks a file's modification time and, when not zero, its
// access time; a zero modification time is any but the one restored.
func checkTimes(t *testing.T, file string, modified, accessed time.Time) {
	t.Helper()
	var st unix.Stat_t
	if err := unix.Stat(file, &st); err != nil {
		t.Fatal(err)
	}
	mtime := time.Unix(0, unix.TimespecToNsec(st.Mtim)).UTC()
	atime := time.Unix(0, unix.TimespecToNsec(st.Atim)).UTC()
	switch {
	case !modified.IsZero() && !mtime.Equal(modified):
		t.Errorf("%s: modified %v, want %v", filepath.Base(file), mtime, modified)
	case modified.IsZero() && mtime.Equal(time.Date(2020, 1, 2, 3, 4, 5, 123456789, time.UTC)):
		t.Errorf("%s: got the restored time", filepath.Base(file))
	case !accessed.IsZero() && !atime.Equal(accessed):
		t.Errorf("%s: accessed %v, want %v", filepath.Base(file), atime, accessed)
	}
}
