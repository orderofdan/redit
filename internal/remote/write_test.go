package remote

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
	"github.com/orderofdan/redit/internal/testutil"
)

func TestWriteInPlace(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "old\n")
	copies := filepath.Join(t.TempDir(), "copies")
	if err := writeInPlace(file, []byte("new\n"), copies); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, file); got != "new\n" {
		t.Errorf("file holds %q", got)
	}
	if left, _ := os.ReadDir(copies); len(left) > 0 {
		t.Errorf("the copy of the original was left behind: %v", left)
	}
}

// WriteAll writes every file, or none: a signal before the first write, or a
// file it cannot open after one it can, leaves each file as it was, with its
// modification time, and no copy behind.
func TestWriteAll(t *testing.T) {
	t.Parallel()
	stopped := make(chan struct{})
	close(stopped)
	tests := []struct {
		name     string
		missing  bool
		stop     <-chan struct{}
		want     []string
		wantErr  error
		errIndex int
	}{
		{name: "written", want: []string{"A\n", "B\n"}},
		{name: "stopped", stop: stopped, want: []string{"a\n", "b\n"}, wantErr: ErrStopped},
		{
			name: "second missing", missing: true, want: []string{"a\n"},
			wantErr: fs.ErrNotExist, errIndex: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
			changes := []Change{
				{File: filepath.Join(dir, "a"), Content: []byte("A\n"), Original: []byte("a\n")},
				{File: filepath.Join(dir, "b"), Content: []byte("B\n"), Original: []byte("b\n")},
			}
			for i, c := range changes {
				if tt.missing && i == 1 {
					continue
				}
				writeDated(t, c.File, "abc"[i:i+1]+"\n", old)
			}
			copies := filepath.Join(t.TempDir(), "copies")
			err := WriteAll(changes, copies, tt.stop, nil)
			batch, _ := errors.AsType[*BatchError](err)
			switch {
			case tt.wantErr == nil && err != nil:
				t.Fatal(err)
			case tt.wantErr != nil && (!errors.Is(err, tt.wantErr) || batch == nil ||
				batch.File != changes[tt.errIndex].File || len(batch.NotPutBack) > 0):
				t.Fatalf(
					"error %v, want a BatchError for %s with %v",
					err,
					changes[tt.errIndex].File,
					tt.wantErr,
				)
			}
			for i, want := range tt.want {
				if got := readTestFile(t, changes[i].File); got != want {
					t.Errorf("%s holds %q, want %q", changes[i].File, got, want)
				}
				if info, statErr := os.Stat(changes[i].File); tt.wantErr != nil &&
					(statErr != nil || !info.ModTime().Equal(old)) {
					t.Errorf("%s was touched: %v", changes[i].File, statErr)
				}
			}
			if left, _ := os.ReadDir(copies); len(left) > 0 {
				t.Errorf("copies of the originals were left behind: %v", left)
			}
		})
	}
}

// A file that changed since redit sent it is not written, nor is any other,
// until the change expects what it holds now; a file that changes again after
// that is a conflict again. A file that already holds its new content is no
// conflict and is not written again. The error names every changed file.
func TestWriteAllConflict(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	changes := []Change{
		{File: filepath.Join(dir, "a"), Content: []byte("A\n"), Original: []byte("a\n")},
		{File: filepath.Join(dir, "b"), Content: []byte("B\n"), Original: []byte("b\n")},
		{File: filepath.Join(dir, "c"), Content: []byte("C\n"), Original: []byte("c\n")},
		{File: filepath.Join(dir, "d"), Content: []byte("D\n"), Original: []byte("d\n")},
	}
	held := []string{"a\n", "someone else's\n", "and another\n", "D\n"}
	for i, text := range held {
		writeDated(t, changes[i].File, text, old)
	}
	copies := filepath.Join(t.TempDir(), "copies")
	untouched := func(what string, files ...int) {
		t.Helper()
		if left, _ := os.ReadDir(copies); len(left) > 0 {
			t.Errorf("%s: copies were left behind: %v", what, left)
		}
		for _, i := range files {
			info, err := os.Stat(changes[i].File)
			if got := readTestFile(t, changes[i].File); got != held[i] || err != nil ||
				!info.ModTime().Equal(old) {
				t.Errorf("%s: %s holds %q, or was touched", what, changes[i].File, got)
			}
		}
	}
	conflict, ok := errors.AsType[*ConflictError](WriteAll(changes, copies, nil, nil))
	if !ok || !slices.Equal(conflict.Files, []string{changes[1].File, changes[2].File}) ||
		string(conflict.Holds[0]) != held[1] || string(conflict.Holds[1]) != held[2] {
		t.Fatalf("conflict %+v, want b and c with what they hold", conflict)
	}
	untouched("after the conflict", 0, 1, 2, 3)
	changes[1].Original, changes[2].Original = conflict.Holds[0], conflict.Holds[1]
	held[2] = "changed again\n"
	writeDated(t, changes[2].File, held[2], old)
	conflict, ok = errors.AsType[*ConflictError](WriteAll(changes, copies, nil, nil))
	if !ok || !slices.Equal(conflict.Files, []string{changes[2].File}) {
		t.Fatalf("conflict %+v, want c again", conflict)
	}
	untouched("after the second conflict", 0, 1, 2, 3)
	changes[2].Original = conflict.Holds[0]
	if err := WriteAll(changes, copies, nil, nil); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"A\n", "B\n", "C\n"} {
		if got := readTestFile(t, changes[i].File); got != want {
			t.Errorf("%s holds %q at the end, want %q", changes[i].File, got, want)
		}
	}
	untouched("d, which held its new content", 3)
}

// writeDated makes a file with content and a modification time.
func writeDated(t *testing.T, file, content string, modified time.Time) {
	t.Helper()
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, modified, modified); err != nil {
		t.Fatal(err)
	}
}

// A shorter content leaves nothing of the longer original behind.
func TestWriteInPlaceShorter(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "a long original line\n")
	if err := writeInPlace(file, []byte("x\n"), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, file); got != "x\n" {
		t.Errorf("file holds %q", got)
	}
}

// A file that does not exist is not created, and the line says so.
func TestWriteInPlaceMissing(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "missing")
	err := writeInPlace(file, []byte("x"), t.TempDir())
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("error %v, want fs.ErrNotExist", err)
	}
	if _, statErr := os.Stat(file); statErr == nil {
		t.Error("the file was created")
	}
	if got := FileProblem(file, err); got != output.Missing(file) {
		t.Errorf("line %q", got)
	}
}

// When the copy of the original cannot be kept, the file is not touched.
func TestWriteInPlaceNoCopy(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "old\n")
	blocker := filepath.Join(t.TempDir(), "copies")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil { // a file where the folder should be
		t.Fatal(err)
	}
	if err := writeInPlace(file, []byte("new\n"), blocker); err == nil {
		t.Fatal("the write went ahead without a copy of the original")
	}
	if got := readTestFile(t, file); got != "old\n" {
		t.Errorf("file holds %q, want it untouched", got)
	}
}

// fakeFile is an open file that fails as a test asks: on the writes it lists,
// counting from 1, or on truncation; its times are those of the real file
// under it.
type fakeFile struct {
	real *os.File // the file under it, whose times setModified sets; nil where none is needed

	content    []byte
	failing    []int
	writes     int
	failResize bool
}

func (f *fakeFile) Truncate(size int64) error {
	if f.failResize {
		return errors.New("read-only file system")
	}
	f.content = f.content[:size]
	return nil
}

func (f *fakeFile) WriteAt(b []byte, _ int64) (int, error) {
	f.writes++
	if slices.Contains(f.failing, f.writes) {
		f.content = append(f.content[:0], b[:len(b)/2]...) // half written, as a full disk leaves it
		return len(b) / 2, errors.New("no space left on device")
	}
	f.content = append(f.content[:0], b...)
	return len(b), nil
}

func (f *fakeFile) ReadAt(b []byte, off int64) (int, error) {
	if off >= int64(len(f.content)) {
		return 0, io.EOF
	}
	n := copy(b, f.content[off:])
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}

func (*fakeFile) Sync() error { return nil }

func (f *fakeFile) Fd() uintptr { return f.real.Fd() }

func (f *fakeFile) Name() string { return f.real.Name() }

func (*fakeFile) Close() error { return nil }

// A failure partway is undone: the original goes back. Only when that fails
// too is the file left incomplete.
func TestReplace(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		failing    []int
		failResize bool
		wantUndone bool
		wantErr    bool
		content    string
	}{
		{name: "written", content: "new!"},
		{
			name:       "truncation refused",
			failResize: true,
			wantUndone: true,
			wantErr:    true,
			content:    "old",
		},
		{
			name:       "write fails, undone",
			failing:    []int{1},
			wantUndone: true,
			wantErr:    true,
			content:    "old",
		},
		{name: "write and undo fail", failing: []int{1, 2}, wantErr: true, content: "o"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := &fakeFile{content: []byte("old"), failing: tt.failing, failResize: tt.failResize}
			err := replace(f, []byte("old"), []byte("new!"))
			var undone *UndoneError
			if (err != nil) != tt.wantErr || errors.As(err, &undone) != tt.wantUndone {
				t.Errorf("error %v; want an error %v, undone %v", err, tt.wantErr, tt.wantUndone)
			}
			if string(f.content) != tt.content {
				t.Errorf("file holds %q, want %q", f.content, tt.content)
			}
		})
	}
}

// fakePending is a file WriteAll opened, with f in place of the open file: a
// real file holding the original, with an old modification time, and a kept
// copy of it.
func fakePending(t *testing.T, f *fakeFile) *pending {
	t.Helper()
	old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	file := filepath.Join(t.TempDir(), "hosts")
	writeDated(t, file, "old", old)
	if err := os.Chtimes(file, time.Now(), time.Now()); err != nil { // as a write leaves it
		t.Fatal(err)
	}
	kept, err := keepCopy(t.TempDir(), "hosts", []byte("old"))
	if err != nil {
		t.Fatal(err)
	}
	if f.real, err = os.Open(file); err != nil { //nolint:gosec // G304: the test's own file.
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.real.Close() })
	return &pending{file: file, f: f, original: []byte("old"), modified: old, kept: kept}
}

// timeRestored says whether the file has its original modification time back.
func timeRestored(t *testing.T, p *pending) bool {
	t.Helper()
	info, err := os.Stat(p.file)
	if err != nil {
		t.Fatal(err)
	}
	return info.ModTime().Equal(p.modified)
}

// settle keeps the copy, holding the original, only when the failed write
// could not be undone, and restores the time only for an undone write.
func TestSettle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		failing  []int
		keptLeft bool
	}{
		{name: "undone", failing: []int{1}},
		{name: "not undone", failing: []int{1, 2}, keptLeft: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := &fakeFile{content: []byte("old"), failing: tt.failing}
			p := fakePending(t, f)
			err := settle(replace(f, []byte("old"), []byte("new!")), p)
			if timeRestored(t, p) == tt.keptLeft {
				t.Errorf("time restored %v, want %v", !tt.keptLeft, tt.keptLeft)
			}
			_, statErr := os.Stat(p.kept)
			if (statErr == nil) != tt.keptLeft {
				t.Fatalf("copy kept %v, want %v", statErr == nil, tt.keptLeft)
			}
			if !tt.keptLeft {
				return
			}
			var failed *WriteError
			if !errors.As(err, &failed) || failed.Kept != p.kept || failed.File != p.file ||
				readTestFile(t, p.kept) != "old" {
				t.Errorf(
					"error %v; want a WriteError naming the file and the copy, which holds the original",
					err,
				)
			}
		})
	}
}

// putBack writes the originals back with their times and deletes their
// copies; a file it cannot put back keeps its copy and is named, and so does
// one that no longer holds what redit wrote, which another program changed
// meanwhile and which putBack leaves as it is (RD-62).
func TestPutBack(t *testing.T) {
	t.Parallel()
	good := fakePending(t, &fakeFile{content: []byte("new!")})
	bad := fakePending(t, &fakeFile{content: []byte("new!"), failing: []int{1}})
	changed := fakePending(t, &fakeFile{content: []byte("theirs")})
	for _, p := range []*pending{good, bad, changed} {
		p.wrote = []byte("new!")
	}
	failed := putBack([]*pending{good, bad, changed})
	if len(failed) != 2 || failed[0].File != bad.file || failed[0].Kept != bad.kept {
		t.Fatalf("failed %+v, want the second and third files", failed)
	}
	if failed[1].File != changed.file || failed[1].Kept != changed.kept ||
		!errors.Is(failed[1], ErrChangedMeanwhile) {
		t.Errorf("the changed file: %+v, want ErrChangedMeanwhile with its copy", failed[1])
	}
	if f, _ := changed.f.(*fakeFile); string(f.content) != "theirs" {
		t.Errorf("the changed file was written: %q", f.content)
	}
	_, problems, _ := notWrittenEnd(
		[]target{{file: changed.file, name: "hosts"}},
		&BatchError{File: "/other", Err: fs.ErrPermission, NotPutBack: failed[1:]},
	)
	if want := output.ChangedMeanwhile(
		changed.file,
		changed.kept,
	); !slices.Contains(
		problems,
		want,
	) {
		t.Errorf("the session said %q, want %q", problems, want)
	}
	if f, _ := good.f.(*fakeFile); string(f.content) != "old" || !timeRestored(t, good) {
		t.Errorf("the first file holds %q, time restored %v", f.content, timeRestored(t, good))
	}
	if _, err := os.Stat(good.kept); err == nil {
		t.Error("the first file's copy was left")
	}
	if readTestFile(t, bad.kept) != "old" {
		t.Error("the second file's copy is not the original")
	}
}

// Every error WriteInPlace returns gets its own line, which says the edited
// copy is kept. A write's own failure gets its line even when it wraps a
// permission error.
func TestWriteProblem(t *testing.T) {
	t.Parallel()
	plain := filepath.Join(t.TempDir(), "plain")
	writeDated(t, plain, "", time.Now())
	under := filepath.Join(plain, "new")
	full := errors.New("no space left on device")
	denied := &fs.PathError{Op: "write", Path: "/etc/hosts", Err: syscall.EACCES}
	const file = "/etc/hosts"
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			"no permission",
			&fs.PathError{Op: "open", Path: file, Err: fs.ErrPermission},
			"Problem: no permission to change " +
				"/etc/hosts. Your edited copy stays on your computer. Use: sudoedit /etc/hosts",
		},
		{
			"missing",
			&fs.PathError{Op: "open", Path: file, Err: fs.ErrNotExist},
			output.Missing(file, output.CopyStays),
		},
		{
			"a folder",
			&fs.PathError{Op: "open", Path: file, Err: syscall.EISDIR},
			output.Folder(file, output.CopyStays),
		},
		{"not regular", ErrNotRegular, output.NotRegular(file, output.CopyStays)},
		{
			"create undone",
			&UndoneError{Err: full, Created: true},
			output.CreateUndone("hosts", full),
		},
		{
			"folder gone",
			&FolderGoneError{Folder: "/etc/gone", Err: fs.ErrNotExist},
			output.MissingFolder(file, "/etc/gone", output.CopyStays),
		},
		{"link appeared", ErrLinkAppeared, output.LinkAppeared(file, output.CopyStays)},
		{
			"lock failed",
			&LockError{Err: syscall.EIO},
			output.LockFailed(file, syscall.EIO, output.CopyStays),
		},
		{
			"replaced",
			fmt.Errorf("%s: %w", file, ErrLeadsElsewhere),
			output.LeadsElsewhere(file, output.CopyStays),
		},

		{
			"created, not removed",
			&WriteError{File: file, Err: full},
			output.WriteFailed(file, "", full),
		},
		{
			"no copy",
			&CopyError{Folder: "/root/.redit/copies", Err: full},
			output.CopyFailed("hosts", "/root/.redit/copies", full),
		},
		{"undone", &UndoneError{Err: full}, output.WriteUndone("hosts", full)},
		{"undone, denied", &UndoneError{Err: denied}, output.WriteUndone("hosts", denied)},
		{
			"incomplete",
			&WriteError{Kept: "/k/hosts.1", Err: full},
			output.WriteFailed(file, "/k/hosts.1", full),
		},
		{
			"incomplete, denied",
			&WriteError{Kept: "/k/hosts.1", Err: denied},
			output.WriteFailed(file, "/k/hosts.1", denied),
		},
		{
			"other",
			errors.New("broken"),
			"Problem: hosts: broken. Your edited copy stays on your computer. " +
				"Run redit again, and if it fails the same way, report it.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := WriteProblem(
				file,
				filepath.Base(file),
				tt.err,
			); got != tt.want { // a session says the file by its name
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
	// A folder replaced by a file at the write: the part is named, never the
	// real /etc/hosts the table above uses.
	notFolder := &fs.PathError{Op: "create", Path: under, Err: syscall.ENOTDIR}
	if got, want := WriteProblem(
		under, under,
		notFolder),

		output.ParentNotFolder(
			under,
			plain,
			output.CopyStays,
		); got != want {
		t.Errorf("a file as a folder: %q, want %q", got, want)
	}
}

// A New file is created only when its change is written: a stop, or another
// file that fails, leaves no file behind, and one that is there by then is a
// conflict until the change expects what it holds.
func TestWriteAllNew(t *testing.T) {
	t.Parallel()
	stopped := make(chan struct{})
	close(stopped)
	tests := []struct {
		name          string
		stop          <-chan struct{}
		secondMissing bool
		created       bool
	}{
		{name: "created", created: true},
		{name: "stopped", stop: stopped},
		{name: "another fails", secondMissing: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			changes := []Change{
				{File: filepath.Join(dir, "new"), Content: []byte("N\n"), New: true},
				{File: filepath.Join(dir, "b"), Content: []byte("B\n"), Original: []byte("b\n")},
			}
			if !tt.secondMissing {
				writeDated(t, changes[1].File, "b\n", time.Now())
			}
			copies := filepath.Join(t.TempDir(), "copies")
			err := WriteAll(changes, copies, tt.stop, nil)
			if (err == nil) != tt.created {
				t.Fatalf("error %v", err)
			}
			if left, _ := os.ReadDir(copies); len(left) > 0 {
				t.Errorf(
					"left in the copies folder, a created file's copy or record among them: %v",
					left,
				)
			}
			_, statErr := os.Stat(changes[0].File)
			switch {
			case tt.created && readTestFile(t, changes[0].File) != "N\n":
				t.Errorf("the new file holds %q", readTestFile(t, changes[0].File))
			case !tt.created && !errors.Is(statErr, fs.ErrNotExist):
				t.Errorf("the new file was left behind: %v", statErr)
			}
		})
	}
}

// A New file someone made meanwhile is a conflict, holding what they wrote,
// and is written over only once the change expects that.
func TestWriteAllNewThereByThen(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "new")
	writeDated(t, file, "theirs\n", time.Now())
	changes := []Change{{File: file, Content: []byte("N\n"), New: true}}
	copies := filepath.Join(t.TempDir(), "copies")
	conflict, ok := errors.AsType[*ConflictError](WriteAll(changes, copies, nil, nil))
	if !ok || !slices.Equal(conflict.Files, []string{file}) ||
		string(conflict.Holds[0]) != "theirs\n" {
		t.Fatalf("conflict %+v", conflict)
	}
	if readTestFile(t, file) != "theirs\n" {
		t.Fatal("their file was written over before the user agreed")
	}
	changes[0].Original, changes[0].Agreed = conflict.Holds[0], true
	if err := WriteAll(changes, copies, nil, nil); err != nil || readTestFile(t, file) != "N\n" {
		t.Errorf("after the user agreed: %v, file holds %q", err, readTestFile(t, file))
	}
}

// createdPending is a file WriteAll created, written through f, which holds
// what WriteAll wrote.
func createdPending(t *testing.T, f *fakeFile) *pending {
	t.Helper()
	file := filepath.Join(t.TempDir(), "new")
	writeDated(t, file, "", time.Now())
	// From an open file, as create takes it: Windows reads a file's ID
	// through its name only when the information came from the name.
	opened, err := os.Open(file) //nolint:gosec // G304: the test's own file.
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close() //nolint:errcheck // read only.
	made, err := opened.Stat()
	if err != nil {
		t.Fatal(err)
	}
	return &pending{file: file, f: f, created: true, made: made, wrote: slices.Clone(f.content)}
}

// A created file whose name leads to another file by now, as when another
// program moved one there, is not removed, and is named as not put back.
func TestUncreateOnlyWhatItMade(t *testing.T) {
	t.Parallel()
	p := createdPending(t, &fakeFile{content: []byte("new")})
	theirs := filepath.Join(t.TempDir(), "theirs")
	writeDated(t, theirs, "theirs\n", time.Now())
	if err := os.Rename(theirs, p.file); err != nil {
		t.Fatal(err)
	}
	notPutBack := putBack([]*pending{p})
	if len(notPutBack) != 1 || !errors.Is(notPutBack[0], ErrNotMade) {
		t.Errorf("putBack: %+v, want the file named as not removed", notPutBack)
	}
	if readTestFile(t, p.file) != "theirs\n" {
		t.Error("redit removed a file it did not make")
	}
	if line := WriteProblem(p.file, p.file, notPutBack[0]); line != output.NotMade(p.file) {
		t.Errorf("said %q", line)
	}
	_, problems, _ := notWrittenEnd(
		[]target{{file: p.file, name: "new"}},
		&BatchError{File: "/other", Err: fs.ErrPermission, NotPutBack: notPutBack},
	)
	if !slices.Contains(problems, output.NotMade(p.file)) {
		t.Errorf("the session said %q", problems)
	}
	gone := createdPending(t, &fakeFile{content: []byte("new")})
	if err := os.Remove(gone.file); err != nil {
		t.Fatal(err)
	}
	if notPutBack := putBack([]*pending{gone}); len(notPutBack) != 0 {
		t.Errorf("a created file already gone: %+v, want it taken as removed", notPutBack)
	}
}

// A New file that is there by the write, even an empty one, is a conflict,
// and a failure in another file, or its folder gone, leaves no file behind.
func TestWriteAllNewFailures(t *testing.T) {
	t.Parallel()
	t.Run("appeared empty", func(t *testing.T) {
		t.Parallel()
		file := filepath.Join(t.TempDir(), "new")
		writeDated(t, file, "", time.Now())
		changes := []Change{{File: file, Content: []byte("N\n"), New: true}}
		if _, ok := errors.AsType[*ConflictError](
			WriteAll(changes, t.TempDir(), nil, nil),
		); !ok ||
			readTestFile(t, file) != "" {
			t.Errorf("an empty file that appeared was written over without a question")
		}
	})
	t.Run("another is a conflict", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		changes := []Change{
			{File: filepath.Join(dir, "new"), Content: []byte("N\n"), New: true},
			{File: filepath.Join(dir, "b"), Content: []byte("B\n"), Original: []byte("b\n")},
		}
		writeDated(t, changes[1].File, "someone else's\n", time.Now())
		_, ok := errors.AsType[*ConflictError](WriteAll(changes, t.TempDir(), nil, nil))
		if _, statErr := os.Stat(changes[0].File); !ok || !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("conflict %v; the new file: %v, want none before the question", ok, statErr)
		}
	})
	t.Run("folder gone", func(t *testing.T) {
		t.Parallel()
		file := filepath.Join(t.TempDir(), "gone", "new")
		err := WriteAll(
			[]Change{{File: file, Content: []byte("N\n"), New: true}},
			t.TempDir(),
			nil,
			nil,
		)
		if gone, ok := errors.AsType[*FolderGoneError](
			err,
		); !ok ||
			gone.Folder != filepath.Dir(file) {
			t.Errorf("error %v, want the folder named", err)
		}
	})
}

// A created file whose write failed, or that is put back, is removed again.
func TestCreatedRemoved(t *testing.T) {
	t.Parallel()
	failed := createdPending(t, &fakeFile{failing: []int{1}})
	err := settle(replace(failed.f, nil, []byte("new")), failed)
	if undone, ok := errors.AsType[*UndoneError](err); !ok || !undone.Created {
		t.Errorf("settle: %v, want an UndoneError for a created file", err)
	}
	written := createdPending(t, &fakeFile{content: []byte("new")})
	if notPutBack := putBack([]*pending{written}); len(notPutBack) != 0 {
		t.Errorf("putBack: %+v", notPutBack)
	}
	for _, p := range []*pending{failed, written} {
		if _, statErr := os.Stat(p.file); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("%s was left: %v", p.file, statErr)
		}
	}
}

// A helper that was busy reading other sessions' files is said as such, and
// one that could not open the files as before (RD-64).
func TestOpenProblemReported(t *testing.T) {
	t.Parallel()
	names := []string{"hosts"}
	for code, want := range map[proto.Code]string{
		proto.CodeOpeningFull: output.HelperBusy(names),
		proto.CodeNotOpened:   output.NotOpened(names),
	} {
		if got := OpenProblem(names, &proto.RemoteError{Code: code}); got != want {
			t.Errorf("%s: %q, want %q", code, got, want)
		}
	}
}

// The lock wait and redit's own timeouts that SECURITY.md and DESIGN.md
// quote are the ones the code has (RD-94).
func TestDocTimes(t *testing.T) {
	t.Parallel()
	seconds := func(d time.Duration) int { return int(d / time.Second) }
	for name, phrases := range map[string][]string{
		"SECURITY.md": {fmt.Sprintf("A lock held by another program is waited on for %d seconds", seconds(lockWait))},
		"docs/DESIGN.md": {
			fmt.Sprintf("redit tries again for up to %d seconds", seconds(lockWait)),
			fmt.Sprintf("It waits %d seconds for a socket to accept and %d seconds for the handshake",
				seconds(dialTimeout), seconds(handshakeTimeout)),
		},
	} {
		doc := testutil.RepoDoc(t, name)
		for _, want := range phrases {
			if !strings.Contains(doc, want) {
				t.Errorf("%s does not say %q", name, want)
			}
		}
	}
	if openTimeout != time.Minute {
		t.Errorf(
			"DESIGN.md says redit waits a minute for the editor to open, but it waits %v",
			openTimeout,
		)
	}
}

// A problem line that only names the file says it by the name the session
// knows it by, as Saved and Waiting do, never by a caller's temporary copy;
// one that gives a command or a place to look keeps the path (RD-97).
func TestWriteProblemNames(t *testing.T) {
	t.Parallel()
	const copyPath, name = "/var/tmp/hostsXYZ", "/etc/hosts"
	targets := []target{{file: "/etc/motd", name: "motd"}, {file: copyPath, name: name}}
	if got := nameIn(targets, copyPath); got != name {
		t.Errorf("named %q, want %q", got, name)
	}
	if got := nameIn(targets, "/other"); got != "/other" {
		t.Errorf("a file not in the session: %q", got)
	}
	full := errors.New("no space left on device")
	for _, tt := range []struct {
		err  error
		want string
	}{
		{fmt.Errorf("%s %w", copyPath, ErrBusy), output.Busy(name, output.CopyStays)},
		{&UndoneError{Err: full}, output.WriteUndone(name, full)},
		{&UndoneError{Err: full, Created: true}, output.CreateUndone(name, full)},
		{&LeftEmptyError{Err: full}, output.CreateLeftEmpty(copyPath, full)},
		{&CopyError{Folder: "/root/.redit/copies", Err: full}, output.CopyFailed(name, "/root/.redit/copies", full)},
		{&WriteError{File: copyPath, Kept: "/k", Err: full}, output.WriteFailed(copyPath, "/k", full)},
		{fmt.Errorf("%s: %w", copyPath, ErrLeadsElsewhere), output.LeadsElsewhere(copyPath, output.CopyStays)},
		{ErrNotMade, output.NotMade(copyPath)},
		{&FolderGoneError{Folder: "/var/tmp", Err: fs.ErrNotExist}, output.MissingFolder(copyPath, "/var/tmp", output.CopyStays)},
		{fmt.Errorf("%s: %w", copyPath, ErrLinkAppeared), output.LinkAppeared(copyPath, output.CopyStays)},
		{&LockError{Err: syscall.EIO}, output.LockFailed(copyPath, syscall.EIO, output.CopyStays)},
		{&fs.PathError{Op: "open", Path: copyPath, Err: fs.ErrPermission}, output.NoPermission(copyPath, output.CopyStays)},
		{&fs.PathError{Op: "open", Path: copyPath, Err: fs.ErrNotExist}, output.Missing(copyPath, output.CopyStays)},
		{&fs.PathError{Op: "open", Path: copyPath, Err: syscall.EMFILE}, output.Problem(name, &fs.PathError{Op: "open", Path: copyPath, Err: syscall.EMFILE}, output.CopyStays)},
	} {
		if got := WriteProblem(copyPath, name, tt.err); got != tt.want {
			t.Errorf("%v: said %q, want %q", tt.err, got, tt.want)
		}
	}
}
