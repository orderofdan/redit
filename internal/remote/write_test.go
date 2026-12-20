package remote

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/output"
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
			err := WriteAll(changes, copies, tt.stop)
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
	conflict, ok := errors.AsType[*ConflictError](WriteAll(changes, copies, nil))
	if !ok || !slices.Equal(conflict.Files, []string{changes[1].File, changes[2].File}) ||
		string(conflict.Holds[0]) != held[1] || string(conflict.Holds[1]) != held[2] {
		t.Fatalf("conflict %+v, want b and c with what they hold", conflict)
	}
	untouched("after the conflict", 0, 1, 2, 3)
	changes[1].Original, changes[2].Original = conflict.Holds[0], conflict.Holds[1]
	held[2] = "changed again\n"
	writeDated(t, changes[2].File, held[2], old)
	conflict, ok = errors.AsType[*ConflictError](WriteAll(changes, copies, nil))
	if !ok || !slices.Equal(conflict.Files, []string{changes[2].File}) {
		t.Fatalf("conflict %+v, want c again", conflict)
	}
	untouched("after the second conflict", 0, 1, 2, 3)
	changes[2].Original = conflict.Holds[0]
	if err := WriteAll(changes, copies, nil); err != nil {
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
// counting from 1, or on truncation.
type fakeFile struct {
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

func (*fakeFile) Sync() error { return nil }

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
// copies; a file it cannot put back keeps its copy and is named.
func TestPutBack(t *testing.T) {
	t.Parallel()
	good := fakePending(t, &fakeFile{content: []byte("new!")})
	bad := fakePending(t, &fakeFile{content: []byte("new!"), failing: []int{1}})
	failed := putBack([]*pending{good, bad})
	if len(failed) != 1 || failed[0].File != bad.file || failed[0].Kept != bad.kept {
		t.Fatalf("failed %+v, want only the second file", failed)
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
			"no copy",
			&CopyError{Folder: "/root/.redit/copies", Err: full},
			output.CopyFailed(file, "/root/.redit/copies", full),
		},
		{"undone", &UndoneError{Err: full}, output.WriteUndone(file, full)},
		{"undone, denied", &UndoneError{Err: denied}, output.WriteUndone(file, denied)},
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
			if got := WriteProblem(file, tt.err); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}
