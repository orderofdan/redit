package local

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

var sessionTime = time.Date(2026, 12, 19, 15, 30, 0, 0, time.UTC)

// Each file gets its own subfolder and keeps its name, so files with the same
// name, or names that differ only in case, never share a path, and no name
// from the server leads out of its subfolder.
func TestNewSession(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "sessions")
	tests := []struct{ path, name string }{
		{"/etc/a.d/override.conf", "override.conf"},
		{"/etc/b.d/override.conf", "override.conf"},
		{"/tmp/A.txt", "A.txt"},
		{"/tmp/a.txt", "a.txt"},
		{"/srv/con", core.SafeName("con")},
		{"..", core.SafeName("..")},
		{".", core.SafeName(".")},
		{"/", core.SafeName("/")},
		{`C:\Users\x\a.txt`, core.SafeName(`C:\Users\x\a.txt`)},
		{"a/../../b", "b"},
		{strings.Repeat("n", 300), strings.Repeat("n", 150)},
	}
	paths := make([]string, len(tests))
	for i, tt := range tests {
		paths[i] = tt.path
	}
	s, err := NewSession(root, "web1", paths, sessionTime)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	// It says what it is before anything else is in it (RD-70).
	if a, ok := aboutOf(
		t,
		s.Dir,
	); !ok || !a.Open || a.Host != "web1" ||
		!slices.Equal(a.Paths, paths) {
		t.Errorf("the new folder says %+v, %v", a, ok)
	}
	if !strings.HasPrefix(filepath.Base(s.Dir), "20261219-153000-") || filepath.Dir(s.Dir) != root {
		t.Errorf("session folder %s", s.Dir)
	}
	seen := map[string]bool{}
	for i, tt := range tests {
		t.Run(
			tt.path,
			func(t *testing.T) {
				t.Parallel()
				file := s.Files[i]
				if filepath.Base(file) != tt.name ||
					filepath.Dir(file) != filepath.Join(s.Dir, strconv.Itoa(i+1)) {
					t.Errorf("%q is at %s, want %s in subfolder %d", tt.path, file, tt.name, i+1)
				}
				if writeErr := s.Write(i, []byte("x")); writeErr != nil {
					t.Errorf("write: %v", writeErr)
				}
			},
		)
		seen[strings.ToLower(s.Files[i])] = true
	}
	if len(seen) != len(tests) {
		t.Error("two files share a path")
	}
	other, err := NewSession(root, "", paths, sessionTime)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Close() })
	if other.Dir == s.Dir {
		t.Error("two sessions at the same time share a folder")
	}
}

func TestSessionFiles(t *testing.T) {
	t.Parallel()
	s := newSession(t, "/etc/hosts")
	if err := s.Write(0, []byte("127.0.0.1 localhost\n")); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Read(0); err != nil || string(got) != "127.0.0.1 localhost\n" {
		t.Errorf("read %q, %v", got, err)
	}
	if err := os.WriteFile(
		s.Files[0],
		bytes.Repeat([]byte("x"), proto.MaxFileSize+1),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Read(0); !errors.Is(err, core.ErrTooLarge) {
		t.Errorf("a copy too large: %v", err)
	}
	if err := s.Remove(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.Dir); err == nil {
		t.Error("the folder is still there")
	}
}

// Folders kept after a cancel or failure are removed two weeks after they
// were made, judged by the time in their names, or after they were last
// opened again (RD-73); other entries stay.
func TestRemoveOld(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	// 20261205-115959 is a second more than 14 days old; 20261205-120000 is exactly 14.
	for _, name := range []string{
		"20261130-120000-aaaaaaaa", "20261205-115959-cccccccc", "20261205-120000-dddddddd",
		"20261218-120000-bbbbbbbb", "notes", "20261101-x",
	} {
		if err := os.MkdirAll(filepath.Join(root, name, "1"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// Opened again 13 days ago, so kept; 15 days ago, so removed (RD-73).
	for name, reopened := range map[string]time.Time{
		"20261120-120000-eeeeeeee": now.Add(-13 * 24 * time.Hour),
		"20261121-120000-ffffffff": now.Add(-15 * 24 * time.Hour),
		// Exactly 14 days ago, so kept; and a time before the folder was
		// made, which counts as never.
		"20261122-120000-gggggggg": now.Add(-14 * 24 * time.Hour),
		"20261123-120000-hhhhhhhh": time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
	} {
		text, err := json.Marshal(sessionAbout{Paths: []string{"/etc/hosts"}, Reopened: reopened})
		if err != nil {
			t.Fatal(err)
		}
		writeFiles(t, map[string]string{filepath.Join(root, name, aboutFile): string(text)})
	}
	if err := RemoveOld(root, now); err != nil {
		t.Fatal(err)
	}
	left, _ := os.ReadDir(root)
	var names []string
	for _, entry := range left {
		names = append(names, entry.Name())
	}
	if want := []string{
		changeLock, // taken while old folders were removed (RD-93)
		"20261101-x",
		"20261120-120000-eeeeeeee",
		"20261122-120000-gggggggg",
		"20261205-120000-dddddddd",
		"20261218-120000-bbbbbbbb",
		"notes",
	}; !slices.Equal(
		names,
		want,
	) {
		t.Errorf("left %q, want %q", names, want)
	}
	if err := RemoveOld(filepath.Join(root, "missing"), now); err != nil {
		t.Errorf("a missing sessions folder: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a missing sessions folder was made, or its lock: %v", err)
	}
}

// A subfolder that cannot be made is a problem, not a half-made session.
func TestFillFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "1"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := fill(dir, "", []string{"/etc/hosts"}); err == nil {
		_ = s.Close()
		t.Error("a session was filled over a file named 1")
	}
}

// leaveDropped makes count session folders under root as sessions whose
// connection dropped leave them.
func leaveDropped(t *testing.T, root string, count int) {
	t.Helper()
	for i := range count {
		s, err := NewSession(
			root,
			"",
			[]string{"/etc/hosts"},
			time.Now().Add(-time.Duration(i)*time.Second),
		)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.MarkDropped(); err != nil {
			t.Fatal(err)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// Only the folders of sessions whose connection dropped are counted, and
// only those made in the last 14 days.
func TestCountDropped(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	now := time.Now()
	if got := CountDropped(filepath.Join(root, "none"), now); got != 0 {
		t.Errorf("no folder: %d", got)
	}
	leaveDropped(t, root, 3)
	kept, err := NewSession(root, "", []string{"/etc/hosts"}, now.Add(time.Hour)) // a cancel's
	if err != nil {
		t.Fatal(err)
	}
	_ = kept.Close()
	old, err := NewSession(root, "", []string{"/etc/hosts"}, now.Add(-sessionAge-time.Hour))
	if err != nil || old.MarkDropped() != nil {
		t.Fatal("could not leave an old marked folder")
	}
	_ = old.Close()
	if got := CountDropped(root, now); got != 3 {
		t.Errorf("counted %d, want 3", got)
	}
}

// While the helper runs, folders older than 14 days go at its hourly look,
// and only while no session is open, so none in use goes (RD-65.7).
func TestSweepOld(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		root := t.TempDir()
		old := filepath.Join(
			root,
			time.Now().Add(-30*24*time.Hour).Format(sessionStamp)+"-aaaaaaaa",
		)
		if err := os.MkdirAll(filepath.Join(old, "1"), 0o700); err != nil {
			t.Fatal(err)
		}
		h := &Helper{Sessions: root, Out: io.Discard, Errors: io.Discard}
		s := newServing(t.Context(), &fakeListener{closed: make(chan struct{})})
		open, _ := s.begin([]string{"hosts"})
		go h.sweepOld(s)
		time.Sleep(3 * sweepLook)
		synctest.Wait()
		if _, err := os.Stat(old); err != nil {
			t.Errorf("an old folder went while a session was open: %v", err)
		}
		s.finished(open)
		time.Sleep(sweepLook)
		synctest.Wait()
		if _, err := os.Stat(old); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the old folder is still there once no session was open: %v", err)
		}
		s.cancel() // the helper ends, and so does the sweep
	})
}

// keptSessions counts the session folders and the bytes their files hold,
// leaving out anything that is not a session folder.
func TestKeptSessions(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFiles(t, map[string]string{
		filepath.Join(root, "20261218-120000-bbbbbbbb", "1", "hosts"): "abc",
		filepath.Join(root, "20261219-120000-cccccccc", "1", "motd"):  "de",
		filepath.Join(root, "notes", "x"):                             "not a session",
	})
	if count, size, err := keptSessions(root); err != nil || count != 2 || size != 5 {
		t.Errorf("%d sessions, %d bytes, %v; want 2 and 5", count, size, err)
	}
	if count, size, err := keptSessions(
		filepath.Join(root, "none"),
	); err != nil || count != 0 ||
		size != 0 {
		t.Errorf("a folder that is not there: %d, %d, %v", count, size, err)
	}
}
