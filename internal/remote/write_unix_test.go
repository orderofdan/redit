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
	if err := writeInPlace(file, []byte("new\n"), t.TempDir()); err != nil {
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
	err := writeInPlace(file, []byte("new\n"), copies)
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
	go func() { done <- writeInPlace(pipe, []byte("x"), t.TempDir()) }()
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

// A link that appears at a New file's name is never written through, even
// after the user agreed to write over what was there.
func TestWriteAllNewLinkAppeared(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("theirs\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "new")
	if err := os.Symlink(target, file); err != nil {
		t.Fatal(err)
	}
	for _, agreed := range []bool{false, true} {
		changes := []Change{
			{
				File:     file,
				Content:  []byte("N\n"),
				New:      true,
				Agreed:   agreed,
				Original: []byte("theirs\n"),
			},
		}
		if err := WriteAll(changes, t.TempDir(), nil); !errors.Is(err, ErrLinkAppeared) {
			t.Errorf("agreed %v: error %v, want ErrLinkAppeared", agreed, err)
		}
	}
	if got := readTestFile(t, target); got != "theirs\n" {
		t.Errorf("the link's target holds %q", got)
	}
}

// O_NOFOLLOW is only for a New file that appeared: opened that way a link is
// refused and its target left alone, while an existing file named through a
// link is written through it, as before.
func TestNoFollowOnlyForNew(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if p, err := prepare(link, t.TempDir(), noFollow); err == nil {
		_ = p.f.Close()
		t.Error("a link was opened without following refused")
	}
	changes := []Change{{File: link, Content: []byte("new\n"), Original: []byte("old\n")}}
	if err := WriteAll(
		changes,
		t.TempDir(),
		nil,
	); err != nil ||
		readTestFile(t, target) != "new\n" {
		t.Errorf(
			"an existing file through a link: %v, target holds %q",
			err,
			readTestFile(t, target),
		)
	}
}

// A New file whose copy cannot be kept is not left behind: the copies folder
// that is a file stops the write before anything is written, and the empty
// file just made is removed (RD-61).
func TestWriteAllNewCopyFails(t *testing.T) {
	t.Parallel()
	file := newTestFile(t)
	copies := writeTestFile(t, "not a folder")
	err := WriteAll([]Change{{File: file, Content: []byte("N\n"), New: true}}, copies, nil)
	if _, ok := errors.AsType[*CopyError](err); !ok {
		t.Errorf("error %v, want a CopyError", err)
	}
	if _, err := os.Lstat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the new file was left behind: %v", err)
	}
}

// A created file that putBack, abandon or settle removes takes its copy and
// record with it, and so does one whose name leads to another file by then,
// which the user is told about at once; one that cannot be removed keeps its
// record, so the next run asks about it (RD-61).
func TestUnmakeRecord(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root may remove a file from a folder it may not write")
	}
	ways := map[string]func(p *pending){
		"putBack": func(p *pending) { putBack([]*pending{p}) },
		"abandon": func(p *pending) { abandon([]*pending{p}) },
		"settle":  func(p *pending) { _ = settle(&UndoneError{Err: errors.New("disk full")}, p) },
	}
	for name, way := range ways {
		for _, tt := range []struct {
			name  string
			stays bool
		}{{"removed", false}, {"another file there", false}, {"cannot be removed", true}} {
			t.Run(name+", "+tt.name, func(t *testing.T) {
				t.Parallel()
				copies := filepath.Join(t.TempDir(), "copies")
				file := newTestFile(t)
				change := Change{File: file, Content: []byte("N\n"), New: true}
				p, err := prepareChange(change, copies)
				if err != nil {
					t.Fatal(err)
				}
				if err := writeRecords([]*pending{p}, []Change{change}); err != nil {
					t.Fatal(err)
				}
				switch tt.name {
				case "another file there":
					if err := os.Rename(writeTestFile(t, "theirs"), file); err != nil {
						t.Fatal(err)
					}
				case "cannot be removed":
					lockFolder(t, filepath.Dir(file))
				}
				way(p)
				closeAll([]*pending{p})
				if _, err := os.Stat(p.kept + keptRecord); (err == nil) != tt.stays {
					t.Errorf("the record is there: %v, want %v", err == nil, tt.stays)
				}
			})
		}
	}
}

// lockFolder makes a folder one may look into but not change until the test
// ends.
func lockFolder(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // G302: a test's own folder.
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(dir, 0o700) //nolint:gosec // G302: so the test's folder can be removed.
	})
}
