package local

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/testutil"
)

// fixtureBegan is when the first of keptFixture's sessions began; each
// next one began an hour later.
var fixtureBegan = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)

// keptFixture makes three sessions under a new root: the oldest from before
// RD-70, with no about file, one kept after a cancel, with an editor's swap
// file beside its first copy, and the newest, open now. It gives the root and
// the sessions, newest first, and the time to list them at, a day later.
func keptFixture(t *testing.T) (root string, made []*Session) {
	t.Helper()
	root = t.TempDir()
	for i, tt := range []struct {
		host  string
		paths []string
	}{
		{"", []string{"/var/spool/cron/crontab"}},
		{"web1", []string{"/etc/hosts", "/etc/motd"}},
		{"web2", []string{"/etc/nginx/nginx.conf"}},
	} {
		s, err := NewSession(root, tt.host, tt.paths, fixtureBegan.Add(time.Duration(i)*time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		for j := range tt.paths {
			if err := s.Write(j, []byte("copy\n")); err != nil {
				t.Fatal(err)
			}
		}
		switch i {
		case 0:
			if err := os.Remove(filepath.Join(s.Dir, aboutFile)); err != nil {
				t.Fatal(err)
			}
		case 1:
			writeFiles(t, map[string]string{filepath.Join(s.Dir, "1", ".hosts.swp"): "swap"})
			if err := s.Describe(
				sessionAbout{Host: "web1", Paths: tt.paths, Kept: "cancelled"},
			); err != nil {
				t.Fatal(err)
			}
		}
		_ = s.Close()
		made = append([]*Session{s}, made...)
	}
	return root, made
}

// listedAt is the time keptFixture's sessions are listed at.
var listedAt = fixtureBegan.Add(24 * time.Hour)

// sessionsFor is redit-local sessions on root, with answers to its
// questions, and what it said.
func sessionsFor(
	t *testing.T,
	root, settingsFile, answers string,
) (c sessionsCmd, out, errs *bytes.Buffer) {
	t.Helper()
	a, out, errs := askerFor(t, "sessions", answers)
	return sessionsCmd{asker: a, root: root, settingsFile: settingsFile, now: listedAt}, out, errs
}

// The list names each kept session, newest first, with its files' names, its
// server, its start and whether it is open or why it was kept; a folder from
// before RD-70 by its copies alone (RD-70).
func TestSessionsList(t *testing.T) {
	t.Parallel()
	root, made := keptFixture(t)
	c, out, _ := sessionsFor(t, root, "", "")
	if status := c.run(t.Context(), nil); status != exitOK {
		t.Fatalf("status %d", status)
	}
	want := output.Sessions(root, []output.KeptSession{
		{
			Names: []string{"nginx.conf"},
			Host:  "web2",
			Began: fixtureBegan.Add(2 * time.Hour),
			Open:  true,
		},
		{
			Names: []string{"hosts", "motd"}, Host: "web1", Began: fixtureBegan.Add(time.Hour),
			Why: output.KeptCancelled, Known: true,
		},
		{Names: []string{"crontab"}, Began: fixtureBegan},
	})
	if out.String() != strings.Join(want, "\n")+"\n" {
		t.Errorf("said %q\nwant %q", out, want)
	}
	// The copies are the files redit-local made, not what an editor left beside them.
	kept, _ := keptFolders(root, listedAt)
	if got := kept[1].files; len(got) != 2 || got[0] != made[1].Files[0] ||
		got[1] != made[1].Files[1] {
		t.Errorf("the copies are %q, want %q", got, made[1].Files)
	}
	c, out, _ = sessionsFor(t, t.TempDir(), "", "")
	if c.run(t.Context(), nil) != exitOK || !strings.HasPrefix(out.String(), "OK: ") {
		t.Errorf("no sessions: said %q", out)
	}
}

// A folder without an about file made in the last minute is one being made,
// and is taken as open.
func TestSessionsBeingMade(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	s, err := NewSession(root, "web1", []string{"/etc/hosts"}, listedAt.Add(-30*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if err := os.Remove(filepath.Join(s.Dir, aboutFile)); err != nil {
		t.Fatal(err)
	}
	if kept, err := keptFolders(
		root,
		listedAt,
	); err != nil || len(kept) != 1 ||
		!kept[0].shown.Open {
		t.Errorf("kept %+v, %v", kept, err)
	}
}

// remove asks first, removes on y or yes, keeps the folder and says so
// otherwise, and leaves a session open now alone; remove all removes every one
// not open; a number that is not there, or arguments it does not take, are
// said.
func TestSessionsRemove(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, answers string
		args          []string
		status        int
		left          int
		said          string
	}{
		{"one, agreed", "y\n", []string{"remove", "2"}, exitOK, 2, output.SessionsRemoved(1)},
		{"one, yes", "Yes\n", []string{"remove", "3"}, exitOK, 2, output.SessionsRemoved(1)},
		{"one, declined", "n\n", []string{"remove", "2"}, exitOK, 3, output.NothingRemoved()},
		{"open now", "y\n", []string{"remove", "1"}, exitFailed, 3, output.SessionOpenNow(1)},
		{"all", "y\n", []string{"remove", "all"}, exitOK, 1, output.SessionsRemoved(2)},
		{"all, declined", "\n", []string{"remove", "all"}, exitOK, 3, output.NothingRemoved()},
		{"not there", "", []string{"remove", "4"}, exitFailed, 3, output.SessionNotThere(4, 3)},
		{"not a number", "", []string{"open", "two"}, exitFailed, 3, output.SessionsUsage()},
		{"another command", "", []string{"clean"}, exitFailed, 3, output.SessionsUsage()},
		{"open, open now", "", []string{"open", "1"}, exitFailed, 3, output.SessionOpenNow(1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root, _ := keptFixture(t)
			c, out, errs := sessionsFor(t, root, "", tt.answers)
			if status := c.run(t.Context(), tt.args); status != tt.status {
				t.Errorf("status %d, want %d; said %q, %q", status, tt.status, out, errs)
			}
			if kept, _ := keptFolders(root, listedAt); len(kept) != tt.left {
				t.Errorf("%d sessions left, want %d", len(kept), tt.left)
			}
			if !strings.HasSuffix(out.String()+errs.String(), tt.said+"\n") {
				t.Errorf("said %q, %q; want %q last", out, errs, tt.said)
			}
		})
	}
}

// remove all with only open sessions removes nothing and says so; stopping
// redit-local at the question removes nothing.
func TestSessionsRemoveNothing(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	s, err := NewSession(root, "web1", []string{"/etc/hosts"}, listedAt.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	c, out, _ := sessionsFor(t, root, "", "y\n")
	if status := c.run(t.Context(), []string{"remove", "all"}); status != exitOK ||
		out.String() != output.SessionsAllOpen()+"\n" {
		t.Errorf("all open: status %d, said %q", status, out)
	}
	root, _ = keptFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	c, _, errs := sessionsFor(t, root, "", "y\n")
	if status := c.run(ctx, []string{"remove", "2"}); status != exitFailed ||
		errs.String() != output.RemoveStopped("sessions")+"\n" {
		t.Errorf("stopped: status %d, said %q", status, errs)
	}
	if kept, _ := keptFolders(root, listedAt); len(kept) != 3 {
		t.Errorf("%d sessions left after a stop", len(kept))
	}
}

// A session with no copies and an editor that is not there are each said as
// the problem they are; TestFolderNotListed, on Unix, a folder that cannot be
// listed.
func TestSessionsProblems(t *testing.T) {
	t.Parallel()
	root, made := keptFixture(t)
	if err := os.RemoveAll(filepath.Dir(made[1].Files[0])); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Dir(made[1].Files[1])); err != nil {
		t.Fatal(err)
	}
	c, _, errs := sessionsFor(t, root, "", "")
	if c.run(t.Context(), []string{"open", "2"}) != exitFailed ||
		errs.String() != output.SessionNoCopies(2)+"\n" {
		t.Errorf("no copies: said %q", errs)
	}
	missing := filepath.Join(t.TempDir(), "editor.exe")
	settings := filepath.Join(t.TempDir(), "settings.toml")
	writeFiles(t, map[string]string{settings: "editor_command = ['" + missing + "']\n"})
	c, _, errs = sessionsFor(t, root, settings, "")
	if c.run(t.Context(), []string{"open", "3"}) != exitFailed ||
		!strings.HasPrefix(
			errs.String(),
			output.EditorNotFound(programName(missing), missing, settings),
		) {
		t.Errorf("no editor: said %q", errs)
	}
	if _, ok := aboutOf(t, made[2].Dir); ok {
		t.Error("failed launch marked the old session as reopened")
	}
}

func TestSessionsOldGaps(t *testing.T) {
	t.Parallel()
	root, made := keptFixture(t)
	dir := made[2].Dir
	if err := os.Remove(made[2].Files[0]); err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(dir, "2", "motd")
	writeFiles(t, map[string]string{second: "copy"})
	for _, gap := range []string{"empty", "absent"} {
		if gap == "absent" {
			if err := os.Remove(filepath.Join(dir, "1")); err != nil {
				t.Fatal(err)
			}
		}
		kept, err := keptFolders(root, listedAt)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(kept[2].files, []string{second}) ||
			!slices.Equal(kept[2].shown.Names, []string{"motd"}) {
			t.Errorf("%s first folder: %+v", gap, kept[2])
		}
	}
}

func sessionEditor(t *testing.T) (settings, record string) {
	t.Helper()
	record = filepath.Join(t.TempDir(), "args")
	t.Setenv(fakeEditorOut, record)
	settings = filepath.Join(t.TempDir(), "settings.toml")
	writeFiles(
		t,
		map[string]string{
			settings: "editor_command = ['" + strings.ReplaceAll(os.Args[0], `'`, `''`) + "']\n",
		},
	)
	return settings, record
}

func openedCopies(t *testing.T, record string) []string {
	t.Helper()
	if !testutil.Eventually(10*time.Second, func() bool {
		info, err := os.Stat(record)
		return err == nil && info.Size() > 0
	}) {
		t.Fatal("the editor did not start")
	}
	starts := readStarts(t, record)
	if len(starts) != 1 {
		t.Fatalf("expected one editor launch, got %q", starts)
	}
	return starts[0]
}

// open starts the chosen editor on the session's copies, the test binary as
// a fake editor, and says they are copies redit writes nothing from.
func TestSessionsOpen(t *testing.T) { // not parallel: it sets the fake editor's variable
	root, made := keptFixture(t)
	settings, record := sessionEditor(t)
	c, out, errs := sessionsFor(t, root, settings, "")
	if status := c.run(t.Context(), []string{"open", "2"}); status != exitOK {
		t.Fatalf("status %d, said %q", status, errs)
	}
	if want := output.SessionOpened(
		[]string{"hosts", "motd"},
		programName(os.Args[0]),
	); out.String() != want+"\n" {
		t.Errorf("said %q, want %q", out, want)
	}
	if got := openedCopies(t, record); !slices.Equal(got, made[1].Files) {
		t.Errorf("the editor got %q, want the session's copies", got)
	}
	// Opening again keeps the copies 14 more days (RD-73).
	if a, _ := aboutOf(
		t,
		made[1].Dir,
	); !a.Reopened.Equal(listedAt) || a.Host != "web1" ||
		a.Kept != "cancelled" {
		t.Errorf("the about file says %+v", a)
	}
}

func TestSessionsOpenPartial(t *testing.T) {
	root, made := keptFixture(t)
	settings, record := sessionEditor(t)
	if err := os.Remove(made[1].Files[1]); err != nil {
		t.Fatal(err)
	}
	c, out, errs := sessionsFor(t, root, settings, "")
	status := c.run(t.Context(), []string{"open", "2"})
	want := output.SessionOpened([]string{"hosts"}, programName(os.Args[0]))
	if status != exitFailed || out.String() != want+"\n" ||
		errs.String() != output.SessionMissing([]string{"motd"}, made[1].Dir)+"\n" {
		t.Errorf("partial open: status %d, said %q, %q", status, out, errs)
	}
	if got := openedCopies(t, record); !slices.Equal(got, made[1].Files[:1]) {
		t.Errorf("partial open: got %q", got)
	}
}

// Opening again a folder from before RD-70 gives it an about file that
// records only the time, so it is kept 14 more days, and its copies are still
// found anew at each look: an editor's swap file beside one while it was
// reopened is not taken as the copy once it is gone (RD-73).
func TestSessionsReopenOld(t *testing.T) {
	settings, record := sessionEditor(t)
	root, made := keptFixture(t)
	before, err := keptFolders(root, listedAt)
	if err != nil {
		t.Fatal(err)
	}
	swap := filepath.Join(made[2].Dir, "1", ".crontab.swp")
	writeFiles(t, map[string]string{swap: "swap"})
	c, _, errs := sessionsFor(t, root, settings, "")
	if status := c.run(t.Context(), []string{"open", "3"}); status != exitOK {
		t.Fatalf("status %d, said %q", status, errs)
	}
	openedCopies(t, record)
	if a, ok := aboutOf(
		t,
		made[2].Dir,
	); !ok || !a.Reopened.Equal(listedAt) || !a.Guessed ||
		a.Paths != nil {
		t.Errorf("the about file says %+v, %v", a, ok)
	}
	if err = os.Remove(swap); err != nil {
		t.Fatal(err)
	}
	after, err := keptFolders(root, listedAt)
	if err != nil {
		t.Fatal(err)
	}
	if want, got := output.Sessions(root, []output.KeptSession{before[2].shown}),
		output.Sessions(
			root,
			[]output.KeptSession{after[2].shown},
		); !slices.Equal(after[2].files, before[2].files) ||
		!slices.Equal(got, want) {
		t.Errorf("listed as %+v, was %+v", after[2], before[2])
	}
}

// redit-local sessions is a command of Main's.
func TestSessionsCommand(t *testing.T) { // not parallel: it sets the folders' variables
	placesIn(t)
	var out, errs bytes.Buffer
	if status := Main([]string{"sessions"}, strings.NewReader(""), &out, &errs); status != exitOK ||
		!strings.HasPrefix(out.String(), "OK: no sessions are kept in ") {
		t.Errorf("status %d, said %q, %q", status, out.String(), errs.String())
	}
}

// redit-local run says at its start that no session is open, as one that
// ended without saying so leaves its sessions marked open; a folder without a
// description stays without one.
func TestClearOpen(t *testing.T) {
	t.Parallel()
	root, made := keptFixture(t)
	clearOpen(root)
	for i, s := range made {
		a, ok := aboutOf(t, s.Dir)
		if a.Open || ok != (i < 2) {
			t.Errorf("session %d says %+v, %v", i+1, a, ok)
		}
	}
	if a, _ := aboutOf(t, made[0].Dir); a.Host != "web2" || len(a.Paths) != 1 {
		t.Errorf("the rest of what it says changed: %+v", a)
	}
}

// A session whose folder is removed after the list was read, as redit-local
// run's cleanup may, is said to be gone when it is opened (RD-93).
func TestSessionsOpenGone(t *testing.T) {
	t.Parallel()
	root, made := keptFixture(t)
	settings := filepath.Join(t.TempDir(), "settings.toml")
	writeFiles(
		t,
		map[string]string{
			settings: "editor_command = ['" + strings.ReplaceAll(os.Args[0], `'`, `''`) + "']\n",
		},
	)
	c, out, errs := sessionsFor(t, root, settings, "")
	kept, err := keptFolders(root, listedAt)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(made[1].Dir); err != nil {
		t.Fatal(err)
	}
	if status := c.open(
		2,
		kept[1],
	); status != exitFailed || errs.String() != output.SessionGone(2)+"\n" ||
		out.Len() != 0 {
		t.Errorf("status %d, said %q, %q", status, out, errs)
	}
}
