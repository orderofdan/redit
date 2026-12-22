package remote

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// umask reads this process's file mode creation mask, without changing it.
func umask(t *testing.T) os.FileMode {
	t.Helper()
	f, err := os.Open("/proc/self/status")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck // read only.
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if value, ok := strings.CutPrefix(scanner.Text(), "Umask:"); ok {
			mask, err := strconv.ParseUint(strings.TrimSpace(value), 8, 32)
			if err != nil {
				t.Fatal(err)
			}
			return os.FileMode(mask)
		}
	}
	t.Fatal("no Umask line in /proc/self/status")
	return 0
}

// A file that does not exist opens empty and is said to be new; Enter with
// content creates it with the mode the umask gives, C or an empty result
// creates nothing.
func TestEditCreates(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, reply string
		keys        []string
		status      int
		last        string
	}{
		{"applied", "new\n", []string{"\r"}, 0, output.Created("new.conf", core.Repairs{})},
		{
			"cancelled",
			"new\n",
			[]string{"c"},
			1,
			output.CancelledWithNew(nil, []string{"new.conf"}),
		},
		{"left empty", "", []string{"\r", "\r"}, 0, output.NotCreated([]string{"new.conf"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize), tt.reply)
			e := newEditTest(t, h)
			file := filepath.Join(t.TempDir(), "new.conf")
			e.start(file)
			e.waitForScreen(t, output.NewFiles([]string{"new.conf"}))
			e.waitForScreen(t, output.Opened([]string{"new.conf"}, "Fake", "", nil, false))
			for i, key := range tt.keys {
				if i > 0 { // the question again, so the keys do not arrive as one paste
					e.waitForScreen(t, output.NothingChangedWithNew(nil, []string{"new.conf"}))
				}
				e.answer(t, key)
			}
			if status := e.finish(t); status != tt.status {
				t.Fatalf("status %d, problems %q", status, e.errs.String())
			}
			e.waitForScreen(t, tt.last)
			info, err := os.Stat(file)
			switch {
			case tt.status == 0 && tt.reply != "":
				if err != nil {
					t.Fatalf("not created: %v", err)
				}
				if readTestFile(t, file) != tt.reply || info.Mode().Perm() != 0o666&^umask(t) {
					t.Errorf("created with mode %v, want %v", info.Mode().Perm(), 0o666&^umask(t))
				}
			case !errors.Is(err, fs.ErrNotExist):
				t.Errorf("a file was created: %v", err)
			}
			if opened := <-h.opened; len(opened.Files[0].Content) != 0 {
				t.Errorf("the helper got %q for a new file", opened.Files[0].Content)
			}
		})
	}
}

// A new file someone made while it was open is a conflict, as a changed file
// is: O writes over it, C leaves theirs.
func TestEditCreateConflict(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"o", "c"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
			e := newEditTest(t, h)
			file := filepath.Join(t.TempDir(), "new.conf")
			e.start(file)
			e.waitForScreen(t, output.Opened([]string{"new.conf"}, "Fake", "", nil, false))
			if err := os.WriteFile(file, []byte("theirs\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			e.answer(t, "\r")
			e.waitForScreen(t, output.Conflict([]string{"new.conf"}, 1))
			e.answer(t, key)
			if key == "o" { // written over theirs, not made
				e.waitForScreen(t, output.Saved("new.conf", core.Repairs{}))
			} else { // redit made nothing, though someone else did
				e.waitForScreen(t, output.CancelledWithNew(nil, []string{"new.conf"}))
			}
			want := map[string]string{"o": "new\n", "c": "theirs\n"}[key]
			wantStatus := map[string]int{"o": 0, "c": 1}[key]
			if status := e.finish(t); status != wantStatus || readTestFile(t, file) != want {
				t.Errorf(
					"status %d, file holds %q; want %d, %q",
					status,
					readTestFile(t, file),
					wantStatus,
					want,
				)
			}
		})
	}
}

// With REDIT_CREATE=ask, redit asks before opening a file that does not
// exist: C cancels with nothing opened, and Y opens it; that Enter does
// nothing is in core's TestCreateAnswerOf.
func TestEditCreateAsks(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"c", "y"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
			e := newEditTest(t, h)
			e.ed.CreateAsks = true
			file := filepath.Join(t.TempDir(), "new.conf")
			e.start(e.file, file)
			e.waitForScreen(t, output.CreateAsk([]string{"new.conf"}))
			e.answer(t, key)
			if key == "c" {
				if status := e.finish(t); status != 1 || len(h.opened) != 0 {
					t.Errorf("status %d, opened %d", status, len(h.opened))
				}
				e.waitForScreen(t, output.CancelledWithNew([]string{"hosts"}, []string{"new.conf"}))
				return
			}
			e.waitForScreen(t, output.Opened([]string{"hosts", "new.conf"}, "Fake", "", nil, false))
			e.answer(t, "c")
			e.finish(t)
		})
	}
}

// Among other files, a new file's end is said apart from the others', in
// the order of the files: saved and left empty, both unchanged, both written.
func TestEditCreateAmongOthers(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		replies []string
		keys    []string
		lines   []string
	}{
		{
			"saved and left empty",
			[]string{"edited\n", ""},
			[]string{"\r"},
			[]string{
				output.Saved("hosts", core.Repairs{}),
				output.NotCreated([]string{"new.conf"}),
			},
		},
		{
			"both unchanged",
			[]string{"old\n", ""},
			[]string{"\r", "\r"},
			[]string{output.Unchanged([]string{"hosts"}), output.NotCreated([]string{"new.conf"})},
		},
		{
			"both written",
			[]string{"edited\n", "new\n"},
			[]string{"\r"},
			[]string{
				output.Saved("hosts", core.Repairs{}),
				output.Created("new.conf", core.Repairs{}),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize))
			h.replies = [][]string{tt.replies}
			e := newEditTest(t, h)
			file := filepath.Join(t.TempDir(), "new.conf")
			e.start(e.file, file)
			e.waitForScreen(t, output.Opened([]string{"hosts", "new.conf"}, "Fake", "", nil, false))
			for i, key := range tt.keys {
				if i > 0 {
					e.waitForScreen(
						t,
						output.NothingChangedWithNew([]string{"hosts"}, []string{"new.conf"}),
					)
				}
				e.answer(t, key)
			}
			if status := e.finish(t); status != 0 {
				t.Fatalf("status %d, problems %q", status, e.errs.String())
			}
			e.waitForScreen(t, strings.Join(tt.lines, "\r\n"))
			if _, err := os.Stat(file); (tt.replies[1] == "") != errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the new file: %v", err)
			}
		})
	}
}
