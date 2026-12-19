package remote

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

func TestWriteInPlace(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "old\n")
	copies := filepath.Join(t.TempDir(), "copies")
	if err := WriteInPlace(file, []byte("new\n"), copies); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, file); got != "new\n" {
		t.Errorf("file holds %q", got)
	}
	if left, _ := os.ReadDir(copies); len(left) > 0 {
		t.Errorf("the copy of the original was left behind: %v", left)
	}
}

// A shorter content leaves nothing of the longer original behind.
func TestWriteInPlaceShorter(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "a long original line\n")
	if err := WriteInPlace(file, []byte("x\n"), t.TempDir()); err != nil {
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
	err := WriteInPlace(file, []byte("x"), t.TempDir())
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
	if err := WriteInPlace(file, []byte("new\n"), blocker); err == nil {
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

// settle keeps the copy, holding the original, only when the write could not
// be undone, and restores the time only for an undone write.
func TestSettle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		failing  []int
		keptLeft bool
		timeSet  bool
	}{
		{name: "written"},
		{name: "undone", failing: []int{1}, timeSet: true},
		{name: "not undone", failing: []int{1, 2}, keptLeft: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			kept, err := keepCopy(t.TempDir(), "hosts", []byte("old"))
			if err != nil {
				t.Fatal(err)
			}
			f := &fakeFile{content: []byte("old"), failing: tt.failing}
			timeSet := false
			err = settle(replace(f, []byte("old"), []byte("new!")), kept, func() error {
				timeSet = true
				return errors.New("operation not permitted") // ignored: the content is the original
			})
			if timeSet != tt.timeSet {
				t.Errorf("time restored %v, want %v", timeSet, tt.timeSet)
			}
			_, statErr := os.Stat(kept)
			if (statErr == nil) != tt.keptLeft {
				t.Fatalf("copy kept %v, want %v", statErr == nil, tt.keptLeft)
			}
			if !tt.keptLeft {
				return
			}
			var failed *WriteError
			if !errors.As(err, &failed) || failed.Kept != kept || readTestFile(t, kept) != "old" {
				t.Errorf(
					"error %v; want a WriteError naming the copy, which holds the original",
					err,
				)
			}
		})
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
