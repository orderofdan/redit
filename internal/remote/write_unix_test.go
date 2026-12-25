//go:build unix

package remote

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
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
		file, file,
		err),

		output.NoPermission(file, output.CopyStays); got != want {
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
		if err := WriteAll(changes, t.TempDir(), nil, nil); !errors.Is(err, ErrLinkAppeared) {
			t.Errorf("agreed %v: error %v, want ErrLinkAppeared", agreed, err)
		}
	}
	if got := readTestFile(t, target); got != "theirs\n" {
		t.Errorf("the link's target holds %q", got)
	}
}

// A file is written only while its name leads to the file redit read (RD-74).
// A name that leads to another path now, such as through a link changed to
// point elsewhere, or a hard link to another file put at the same path, is
// ErrLeadsElsewhere, with nothing written there and no copy left. Another
// file at the same path, as an editor that renames a new file over the old
// one leaves, is a conflict whatever it holds, which says it was replaced;
// agreeing to it writes that file only. A file named through a link that
// still leads to it is written through it.
func TestWriteAllOnlyTheFileRead(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name   string
		swap   func(t *testing.T, file, other string)
		other  string // what the other file holds
		result string // written, elsewhere or conflict
	}{
		{"the same file", func(*testing.T, string, string) {}, "same\n", "written"},
		{"renamed over", renameOver, "same\n", "conflict"},
		{"renamed over, other content", renameOver, "theirs\n", "conflict"},
		{"a link to another", linkedBy(os.Symlink), "same\n", "elsewhere"},
		{"a hard link to another", linkedBy(os.Link), "same\n", "elsewhere"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			file, other, via := filepath.Join(
				dir,
				"file",
			), filepath.Join(
				dir,
				"other",
			), filepath.Join(
				dir,
				"via",
			)
			for f, text := range map[string]string{file: "same\n", other: tt.other} {
				if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(file, via); err != nil {
				t.Fatal(err)
			}
			read, err := os.Stat(via)
			if err != nil {
				t.Fatal(err)
			}
			resolved, err := filepath.EvalSymlinks(via)
			if err != nil {
				t.Fatal(err)
			}
			tt.swap(t, file, other)
			copies := filepath.Join(t.TempDir(), "copies")
			changes := []Change{
				{
					File:     via,
					Content:  []byte("new\n"),
					Original: []byte("same\n"),
					Read:     read,
					Resolved: resolved,
				},
			}
			err = WriteAll(changes, copies, nil, nil)
			if left, _ := os.ReadDir(copies); len(left) > 0 {
				t.Errorf("copies were left behind: %v", left)
			}
			switch tt.result {
			case "written":
				if err != nil || readTestFile(t, file) != "new\n" {
					t.Errorf("error %v, the file holds %q", err, readTestFile(t, file))
				}
			case "elsewhere":
				if !errors.Is(err, ErrLeadsElsewhere) || readTestFile(t, other) != tt.other {
					t.Errorf("error %v, the other file holds %q", err, readTestFile(t, other))
				}
			default:
				agreeToReplaced(t, changes, err)
				if err = WriteAll(
					changes,
					copies,
					nil, nil); err != nil ||
					readTestFile(t, file) != "new\n" {
					t.Errorf(
						"after agreeing: error %v, the file holds %q",
						err,
						readTestFile(t, file),
					)
				}
			}
		})
	}
}

// linkedBy gives a swap that puts a link to other, made by link, in file's
// place.
func linkedBy(link func(oldname, newname string) error) func(t *testing.T, file, other string) {
	return func(t *testing.T, file, other string) {
		t.Helper()
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
		if err := link(other, file); err != nil {
			t.Fatal(err)
		}
	}
}

// renameOver puts other in file's place, as vim and sed -i save.
func renameOver(t *testing.T, file, other string) {
	t.Helper()
	if err := os.Rename(other, file); err != nil {
		t.Fatal(err)
	}
}

// agreeToReplaced checks that err is a conflict about the one change's file,
// saying it was replaced, and agrees to write over it, as O does.
func agreeToReplaced(t *testing.T, changes []Change, err error) {
	t.Helper()
	conflict, ok := errors.AsType[*ConflictError](err)
	if !ok || !conflict.Replaced || len(conflict.Infos) != 1 {
		t.Fatalf("error %v, want a conflict saying the file was replaced", err)
	}
	conflict.Agree(changes)
}

// After the user agrees to write over a New file that appeared, another file
// renamed into its place during the question is asked about again, not
// written (RD-74).
func TestWriteAllNewAgreedPinned(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file, other := filepath.Join(dir, "new.conf"), filepath.Join(dir, "other")
	for _, f := range []string{file, other} {
		if err := os.WriteFile(f, []byte("theirs\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	copies := filepath.Join(t.TempDir(), "copies")
	changes := []Change{{File: file, Content: []byte("N\n"), New: true}}
	conflict, ok := errors.AsType[*ConflictError](WriteAll(changes, copies, nil, nil))
	if !ok || conflict.Replaced {
		t.Fatalf("conflict %+v, want one for the file that appeared", conflict)
	}
	conflict.Agree(changes)
	renameOver(t, file, other)
	err := WriteAll(changes, copies, nil, nil)
	agreeToReplaced(t, changes, err)
	if got := readTestFile(t, file); got != "theirs\n" {
		t.Errorf("the file holds %q", got)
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
	if p, err := prepare(link, t.TempDir(), noFollow, nil); err == nil {
		_ = p.f.Close()
		t.Error("a link was opened without following refused")
	}
	changes := []Change{{File: link, Content: []byte("new\n"), Original: []byte("old\n")}}
	if err := WriteAll(
		changes,
		t.TempDir(),
		nil, nil); err != nil ||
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
	err := WriteAll([]Change{{File: file, Content: []byte("N\n"), New: true}}, copies, nil, nil)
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

// holdLock locks a file as another redit's write does, until the test ends
// or the lock it gives is closed.
func holdLock(t *testing.T, file string) *os.File {
	t.Helper()
	f, err := os.Open(file) //nolint:gosec // G304: the test's own file.
	if err != nil {
		t.Fatal(err)
	}
	if err := lockFile(f, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// A write waits for another redit's lock on its file: once that redit is
// done, it finds what that redit wrote and asks, rather than writing over it;
// a lock held past lockWait stops the write with ErrBusy, before anything is
// written, said by its own line (RD-62).
func TestWriteAllWaitsForALock(t *testing.T) {
	t.Parallel()
	t.Run("released", func(t *testing.T) {
		t.Parallel()
		file := writeTestFile(t, "old\n")
		synctest.Test(t, func(t *testing.T) {
			other := holdLock(t, file)
			go func() {
				time.Sleep(time.Second)
				_ = os.WriteFile(
					file,
					[]byte("theirs\n"),
					0o600,
				) // the other redit's write; checked below
				_ = other.Close()
			}()
			change := Change{File: file, Content: []byte("mine\n"), Original: []byte("old\n")}
			var waited []string
			err := WriteAll(
				[]Change{change},
				filepath.Join(t.TempDir(), "copies"),
				nil,
				func(f string) { waited = append(waited, f) },
			)
			if _, ok := errors.AsType[*ConflictError](err); !ok {
				t.Errorf("error %v, want a conflict with what the other redit wrote", err)
			}
			if !slices.Equal(waited, []string{file}) {
				t.Errorf("waiting was told %q, want the file once (RD-80)", waited)
			}
		})
		if got := readTestFile(t, file); got != "theirs\n" {
			t.Errorf("the file holds %q", got)
		}
	})
	t.Run("held", func(t *testing.T) {
		t.Parallel()
		file := writeTestFile(t, "old\n")
		holdLock(t, file)
		var err error
		synctest.Test(t, func(t *testing.T) {
			change := Change{File: file, Content: []byte("mine\n"), Original: []byte("old\n")}
			err = WriteAll([]Change{change}, filepath.Join(t.TempDir(), "copies"), nil, nil)
		})
		if !errors.Is(err, ErrBusy) || readTestFile(t, file) != "old\n" {
			t.Errorf(
				"error %v, file %q; want ErrBusy and the file as it was",
				err,
				readTestFile(t, file),
			)
		}
		if got := WriteProblem(file, file, err); got != output.Busy(file, output.CopyStays) {
			t.Errorf("said %q", got)
		}
	})
}

// flockGives makes flock give errs in turn, and the last of them from then
// on, as another file system would, and counts the calls (RD-77).
func flockGives(t *testing.T, errs ...error) *int {
	t.Helper()
	calls, kept := 0, flock
	flock = func(int, int) error {
		err := errs[min(calls, len(errs)-1)]
		calls++
		return err
	}
	t.Cleanup(func() { flock = kept })
	return &calls
}

// Each flock error means what docs/research/flock-errors.md found: a lock
// another program holds; one that may be held, as SMB reports it, or a
// signal that ended the wait, which keep their reason; a file system without
// locks, where redit goes on without one; or a real failure (RD-77).
func TestLockResult(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err, want error
	}{
		{nil, nil},
		{syscall.EWOULDBLOCK, errLocked},
		{syscall.EACCES, errLocked},
		{syscall.EDEADLK, errLocked},
		{syscall.EINTR, errLocked},
		{syscall.ENOLCK, errNoLocks},
		{syscall.ENOTSUP, errNoLocks},
		{syscall.EOPNOTSUPP, errNoLocks},
		{syscall.ENOSYS, errNoLocks},
		{syscall.EIO, syscall.EIO},
		{syscall.EBADF, syscall.EBADF},
		{syscall.ESTALE, syscall.ESTALE},
		{syscall.Errno(524), syscall.Errno(524)},
	} {
		got := lockResult(tt.err)
		if !errors.Is(got, tt.want) || (tt.want == nil) != (got == nil) {
			t.Errorf("%v: %v, want %v", tt.err, got, tt.want)
		}
		if errors.Is(tt.want, errLocked) && !errors.Is(tt.err, syscall.EWOULDBLOCK) &&
			!errors.Is(got, tt.err) {
			t.Errorf("%v: %v does not keep its reason", tt.err, got)
		}
	}
}

// A lock that fails for another reason, such as a disk error, writes
// nothing, keeps no copy, and is said with its reason; a file redit made
// whose lock fails so is removed again (RD-77).
func TestLockFailureWritesNothing(t *testing.T) { //nolint:paralleltest // sets flock.
	flockGives(t, syscall.EIO)
	file := writeTestFile(t, "old\n")
	copies := filepath.Join(t.TempDir(), "copies")
	err := WriteAll(
		[]Change{{File: file, Content: []byte("new\n"), Original: []byte("old\n")}},
		copies,
		nil, nil)

	batch, ok := errors.AsType[*BatchError](err)
	if !ok ||
		WriteProblem(
			file,
			file,
			batch.Err,
		) != output.LockFailed(
			file,
			syscall.EIO,
			output.CopyStays,
		) {
		t.Errorf("error %v", err)
	}
	if got := readTestFile(t, file); got != "old\n" {
		t.Errorf("the file holds %q", got)
	}
	if left, _ := os.ReadDir(copies); len(left) > 0 {
		t.Errorf("copies were left behind: %v", left)
	}
	made := filepath.Join(t.TempDir(), "new.conf")
	if _, ok := errors.AsType[*LockError](
		WriteAll([]Change{{File: made, Content: []byte("N\n"), New: true}}, copies, nil, nil),
	); !ok {
		t.Error("creating: no LockError")
	}
	if _, err := os.Lstat(made); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the file made is still there: %v", err)
	}
}

// A signal that ends a lock that waits tries it again; one that ends a lock
// that does not wait counts as held, so the write looks at stop before it
// tries again (RD-77).
func TestLockInterrupted(t *testing.T) { //nolint:paralleltest // sets flock.
	f, err := os.Open(writeTestFile(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	calls := flockGives(t, syscall.EINTR, nil)
	if err := lockFile(f, true); err != nil || *calls != 2 {
		t.Errorf("waiting: error %v after %d calls, want none after 2", err, *calls)
	}
	calls = flockGives(t, syscall.EINTR)
	if err := lockFile(f, false); !errors.Is(err, errLocked) || *calls != 1 {
		t.Errorf("not waiting: error %v after %d calls, want held after 1", err, *calls)
	}
}

// A lock still refused when the wait for it ends is said as another
// program's lock only when flock said so; a refusal such as EACCES, which a
// security module gives too, is said with its reason (RD-77).
func TestLockRefusalLasting(t *testing.T) { //nolint:paralleltest // sets flock.
	for _, tt := range []struct {
		err  error
		want error
	}{
		{syscall.EWOULDBLOCK, ErrBusy},
		{syscall.EACCES, syscall.EACCES},
	} {
		flockGives(t, tt.err)
		synctest.Test(t, func(t *testing.T) {
			file := writeTestFile(t, "old\n")
			err := WriteAll(
				[]Change{{File: file, Content: []byte("new\n"), Original: []byte("old\n")}},
				filepath.Join(t.TempDir(), "copies"),
				nil, nil)

			if !errors.Is(err, tt.want) {
				t.Errorf("%v: error %v, want %v", tt.err, err, tt.want)
			}
		})
	}
}

// While one of its files is locked by another program, a session lets go of
// the others, so two sessions that each hold a file the other needs do not
// wait on each other, and writes once the lock is gone (RD-62).
func TestWriteAllLetsGoWhileWaiting(t *testing.T) {
	t.Parallel()
	x, y := writeTestFile(t, "old\n"), writeTestFile(t, "old\n")
	other := holdLock(t, y)
	synctest.Test(t, func(t *testing.T) {
		var err error
		var session sync.WaitGroup
		session.Go(func() {
			changes := []Change{
				{File: x, Content: []byte("new\n"), Original: []byte("old\n")},
				{File: y, Content: []byte("new\n"), Original: []byte("old\n")},
			}
			err = WriteAll(changes, filepath.Join(t.TempDir(), "copies"), nil, nil)
		})
		synctest.Wait()         // the session waits for y
		probe := holdLock(t, x) // fails the test unless the session let go of x
		_ = probe.Close()
		_ = other.Close()
		session.Wait()
		if err != nil {
			t.Errorf("error %v, want the write once the lock was gone", err)
		}
	})
	if readTestFile(t, x) != "new\n" || readTestFile(t, y) != "new\n" {
		t.Errorf("the files hold %q and %q", readTestFile(t, x), readTestFile(t, y))
	}
}

// A session that gives up on a locked file, at the time limit or at a
// signal, leaves nothing: no copy or record, and no New file, which it never
// made, as the files that exist are opened first (RD-62).
func TestWriteAllWaitLeavesNothing(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		stopped bool
		want    error
	}{{"time limit", false, ErrBusy}, {"signal", true, ErrStopped}} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			made, locked := newTestFile(t), writeTestFile(t, "old\n")
			holdLock(t, locked)
			copies := filepath.Join(t.TempDir(), "copies")
			var err error
			synctest.Test(t, func(*testing.T) {
				stop := make(chan struct{})
				if tt.stopped {
					time.AfterFunc(time.Second, func() { close(stop) })
				}
				changes := []Change{
					{File: made, Content: []byte("N\n"), New: true},
					{File: locked, Content: []byte("new\n"), Original: []byte("old\n")},
				}
				err = WriteAll(changes, copies, stop, nil)
			})
			if !errors.Is(err, tt.want) {
				t.Errorf("error %v, want %v", err, tt.want)
			}
			if _, err := os.Lstat(made); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the New file is there: %v", err)
			}
			if left, _ := os.ReadDir(copies); len(left) > 0 {
				t.Errorf("left in the copies folder: %v", left)
			}
		})
	}
}

// A New file that is there and locked by another program by the write, as
// one that program made a moment before, is waited for and left alone, never
// removed (RD-62).
func TestWriteAllNewLocked(t *testing.T) {
	t.Parallel()
	file := newTestFile(t)
	writeOver(t, file, "theirs\n")
	holdLock(t, file)
	var err error
	synctest.Test(t, func(t *testing.T) {
		err = WriteAll(
			[]Change{{File: file, Content: []byte("N\n"), New: true}},
			filepath.Join(t.TempDir(), "copies"),
			nil, nil)
	})
	if !errors.Is(err, ErrBusy) || readTestFile(t, file) != "theirs\n" {
		t.Errorf("error %v, file %q; want ErrBusy and their file", err, readTestFile(t, file))
	}
}

// A created file that another program changed after redit wrote it is not
// removed when a later file fails, and is named without a kept copy (RD-62).
func TestPutBackMadeChanged(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	file := newTestFile(t)
	change := Change{File: file, Content: []byte("N\n"), New: true}
	p, err := prepareChange(change, copies)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll([]*pending{p})
	p.wrote = []byte("N\n")
	writeOver(t, file, "theirs\n")
	failed := putBack([]*pending{p})
	if len(failed) != 1 || failed[0].Kept != "" || !errors.Is(failed[0], ErrChangedMeanwhile) {
		t.Errorf("failed %+v, want ErrChangedMeanwhile without a kept copy", failed)
	}
	if readTestFile(t, file) != "theirs\n" {
		t.Error("the changed file was removed or written")
	}
}

// A file redit just created that another program locked at that moment is
// left there, never removed from under that program, and is found as a file
// that appeared (RD-62). Not parallel: it sets create's hook, which the
// parallel tests, run after it, leave unset.
func TestCreateLockedAtOnce(t *testing.T) { //nolint:paralleltest // sets afterCreate, as above.
	file := newTestFile(t)
	afterCreate = func(name string) { holdLock(t, name) }
	t.Cleanup(func() { afterCreate = nil })
	var err error
	synctest.Test(t, func(t *testing.T) {
		err = WriteAll(
			[]Change{{File: file, Content: []byte("N\n"), New: true}},
			filepath.Join(t.TempDir(), "copies"),
			nil, nil)
	})
	afterCreate = nil
	if !errors.Is(err, ErrBusy) {
		t.Errorf("error %v, want ErrBusy", err)
	}
	if _, err := os.Lstat(file); err != nil {
		t.Errorf("the file another program had open was removed: %v", err)
	}
}

// A file redit just created that it cannot look at is left there, empty,
// since without its identity no removal can tell it from a file another
// program put at the name meanwhile (RD-105). Not parallel: it sets create's
// look, which the parallel tests leave as it is.
func TestCreateLookFails(t *testing.T) { //nolint:paralleltest // sets lookAtMade.
	file := newTestFile(t)
	failed := errors.New("look failed")
	look := lookAtMade
	lookAtMade = func(*os.File) (os.FileInfo, error) { return nil, failed }
	t.Cleanup(func() { lookAtMade = look })
	err := WriteAll(
		[]Change{{File: file, Content: []byte("N\n"), New: true}},
		filepath.Join(t.TempDir(), "copies"),
		nil, nil)
	if got, want := WriteProblem(
		file,
		"new",
		err,
	), output.CreateLeftEmpty(
		file,
		failed,
	); got != want {
		t.Errorf("said %q, want %q", got, want)
	}
	if got := readTestFile(t, file); got != "" {
		t.Errorf("the file holds %q, want it left empty", got)
	}
}

// Waiting on a locked file that exists creates no New file of the session,
// rather than making and removing it at every try (RD-62). Not parallel, as
// TestCreateLockedAtOnce.
func TestWaitCreatesNothing(t *testing.T) { //nolint:paralleltest // sets afterCreate.
	made, locked := newTestFile(t), writeTestFile(t, "old\n")
	holdLock(t, locked)
	var creates atomic.Int32
	afterCreate = func(string) { creates.Add(1) }
	t.Cleanup(func() { afterCreate = nil })
	synctest.Test(t, func(t *testing.T) {
		changes := []Change{
			{File: made, Content: []byte("N\n"), New: true},
			{File: locked, Content: []byte("new\n"), Original: []byte("old\n")},
		}
		if err := WriteAll(
			changes,
			filepath.Join(t.TempDir(), "copies"),
			nil, nil); !errors.Is(
			err,
			ErrBusy,
		) {
			t.Errorf("error %v, want ErrBusy", err)
		}
	})
	if n := creates.Load(); n != 0 {
		t.Errorf("the New file was made %d times while the session waited", n)
	}
}

// The first read of a file to edit, after its checks, reads at most the
// size redit edits and refuses a pipe at once, so a name swapped since the
// checks can neither fill memory nor make redit wait (RD-65.3).
func TestReadBounded(t *testing.T) {
	t.Parallel()
	large := writeTestFile(t, strings.Repeat("a", proto.MaxFileSize+1))
	if _, _, err := readBounded(large, 0); !errors.Is(err, core.ErrTooLarge) {
		t.Errorf("a file over the limit: %v, want ErrTooLarge", err)
	}
	pipe := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, _, err := readBounded(pipe, 0)
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, ErrNotRegular) {
			t.Errorf("a pipe: %v, want ErrNotRegular", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("readBounded waited on the pipe")
	}
	if text, _, err := readBounded(
		writeTestFile(t, "a\n"),
		0,
	); err != nil ||
		string(text) != "a\n" {
		t.Errorf("a plain file: %q, %v", text, err)
	}
}

// readChange makes a file holding "same\n" in a folder whose path has no
// links, as macOS's temporary folders have, and a change to it that notes
// the file and its path as redit reads them (RD-74).
func readChange(t *testing.T) (file string, c Change) {
	t.Helper()
	file = filepath.Join(resolvedTemp(t), "file")
	if err := os.WriteFile(file, []byte("same\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	read, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	return file, Change{
		File:     file,
		Content:  []byte("new\n"),
		Original: []byte("same\n"),
		Read:     read,
		Resolved: file,
	}
}

// sameBeside makes the file other beside file, holding "same\n".
func sameBeside(t *testing.T, file string) string {
	t.Helper()
	other := filepath.Join(filepath.Dir(file), "other")
	if err := os.WriteFile(other, []byte("same\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return other
}

// An existing file replaced again while the user was asked about its first
// replacement is asked about again, and nothing is written (RD-74).
func TestWriteAllReplacedAgain(t *testing.T) {
	t.Parallel()
	file, change := readChange(t)
	changes := []Change{change}
	copies := filepath.Join(t.TempDir(), "copies")
	for range 2 {
		renameOver(t, file, sameBeside(t, file))
		agreeToReplaced(t, changes, WriteAll(changes, copies, nil, nil))
	}
	if got := readTestFile(t, file); got != "same\n" {
		t.Errorf("the file holds %q", got)
	}
}

// A link swapped in at the name between prepareRead's look and its open is
// found once the file is open: the file opened is not the regular file at
// the path read, so nothing is written to it (RD-74).
func TestWriteAllLinkAtTheOpen(t *testing.T) { //nolint:paralleltest // sets beforeOpen.
	file, change := readChange(t)
	other := sameBeside(t, file)
	opened := false
	beforeOpen = func(string) {
		opened = true
		linkedBy(os.Symlink)(t, file, other)
	}
	t.Cleanup(func() { beforeOpen = nil })
	if err := WriteAll(
		[]Change{change},
		t.TempDir(),
		nil, nil); !opened ||
		!errors.Is(err, ErrLeadsElsewhere) {
		t.Errorf("error %v, reached the open %v; want ErrLeadsElsewhere after it", err, opened)
	}
	if got := readTestFile(t, other); got != "same\n" {
		t.Errorf("the other file holds %q", got)
	}
}

// A New file that appeared as a hard link to a file elsewhere is not asked
// about: nothing is written there (RD-74).
func TestWriteAllNewHardLink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file, other := filepath.Join(dir, "new.conf"), filepath.Join(dir, "other")
	if err := os.WriteFile(other, []byte("theirs\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(other, file); err != nil {
		t.Fatal(err)
	}
	changes := []Change{{File: file, Content: []byte("N\n"), New: true}}
	if err := WriteAll(changes, t.TempDir(), nil, nil); !errors.Is(err, ErrLeadsElsewhere) {
		t.Errorf("error %v, want ErrLeadsElsewhere", err)
	}
	if got := readTestFile(t, other); got != "theirs\n" {
		t.Errorf("the other file holds %q", got)
	}
}

// statInfo is a file's information with the owner and number of names
// given, as a test cannot make a file another user owns.
type statInfo struct {
	fs.FileInfo
	st *syscall.Stat_t
}

func (i statInfo) Sys() any {
	if i.st == nil {
		return nil
	}
	return i.st
}

// A replacement is asked about only with one name and the read file's
// owner; a file whose owner is unknown is not (RD-74).
func TestPlainReplacement(t *testing.T) {
	t.Parallel()
	read := statInfo{st: &syscall.Stat_t{Nlink: 1, Uid: 1000}}
	for _, tt := range []struct {
		name string
		now  statInfo
		want bool
	}{
		{"one name, same owner", statInfo{st: &syscall.Stat_t{Nlink: 1, Uid: 1000}}, true},
		{"two names", statInfo{st: &syscall.Stat_t{Nlink: 2, Uid: 1000}}, false},
		{"another owner", statInfo{st: &syscall.Stat_t{Nlink: 1, Uid: 0}}, false},
		{"owner unknown", statInfo{}, false},
	} {
		if got := plainReplacement(tt.now, read); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A write a signal is already stopping says nothing of waiting, though the
// signal ended its lock as a held one would (RD-80).
func TestNoWaitingWhenStopped(t *testing.T) { //nolint:paralleltest // sets flock.
	flockGives(t, syscall.EINTR)
	stop := make(chan struct{})
	close(stop)
	file := writeTestFile(t, "old\n")
	waited := false
	err := WriteAll(
		[]Change{{File: file, Content: []byte("new\n"), Original: []byte("old\n")}},
		filepath.Join(t.TempDir(), "copies"),
		stop,
		func(string) { waited = true },
	)
	if !errors.Is(err, ErrStopped) || waited {
		t.Errorf("error %v, waiting said %v; want ErrStopped and no waiting", err, waited)
	}
}

// A file put in place of the one redit read that is not an editor's save is
// refused as soon as it is opened, before it is locked, read or copied: a
// hard link to another file that another program holds a lock on is said to
// lead elsewhere at once, not waited for (RD-91).
func TestWriteAllRefusedBeforeLocking(t *testing.T) {
	t.Parallel()
	file, change := readChange(t)
	other := sameBeside(t, file)
	linkedBy(os.Link)(t, file, other)
	for _, locked := range []bool{false, true} {
		if locked {
			holdLock(t, other)
		}
		copies := filepath.Join(t.TempDir(), "copies")
		if err := WriteAll([]Change{change}, copies, nil, nil); !errors.Is(err, ErrLeadsElsewhere) {
			t.Errorf("locked %v: error %v, want ErrLeadsElsewhere", locked, err)
		}
		// Not even made for a moment: the folder comes with the first copy.
		if _, err := os.Stat(copies); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("locked %v: the copies folder was made: %v", locked, err)
		}
	}
}

// A folder above the file swapped for a link to another folder between the
// look and the open, holding a file that passes for an editor's save, is
// found by the folder's identity: nothing is written there (RD-91).
func TestWriteAllFolderSwapped(t *testing.T) { //nolint:paralleltest // sets beforeOpen.
	top := resolvedTemp(t)
	sub, decoy := filepath.Join(top, "sub"), filepath.Join(top, "decoy")
	for _, dir := range []string{sub, decoy} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(sub, "file")
	for _, f := range []string{file, filepath.Join(decoy, "file")} {
		if err := os.WriteFile(f, []byte("same\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	folder, err := os.Stat(sub)
	if err != nil {
		t.Fatal(err)
	}
	beforeOpen = func(string) {
		if renameErr := os.Rename(sub, sub+".aside"); renameErr != nil {
			t.Error(renameErr)
		}
		if linkErr := os.Symlink(decoy, sub); linkErr != nil {
			t.Error(linkErr)
		}
	}
	t.Cleanup(func() { beforeOpen = nil })
	change := Change{
		File: file, Content: []byte("new\n"), Original: []byte("same\n"),
		Read: read, Resolved: file, Folder: folder,
	}
	if err = WriteAll([]Change{change}, t.TempDir(), nil, nil); !errors.Is(err, ErrLeadsElsewhere) {
		t.Errorf("error %v, want ErrLeadsElsewhere", err)
	}
	if got := readTestFile(t, filepath.Join(decoy, "file")); got != "same\n" {
		t.Errorf("the decoy holds %q", got)
	}
}

// A record names the path the name led to when redit read the file, so a
// file reached through a link to its folder is recorded by its real path,
// which a later run puts the original back into without a link (RD-90).
func TestRecordedNameThroughAFolderLink(t *testing.T) {
	t.Parallel()
	top := resolvedTemp(t)
	realDir, link := filepath.Join(top, "real"), filepath.Join(top, "link")
	if err := os.Mkdir(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realDir, link); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(realDir, "f")
	if err := os.WriteFile(file, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	got, err := recordedName(Change{File: filepath.Join(link, "f"), Resolved: file}, info)
	if err != nil || got != file {
		t.Errorf("recorded %q, %v; want %q", got, err, file)
	}
}
