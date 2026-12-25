package local

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
	"github.com/orderofdan/redit/internal/testutil"
)

// serversFor is redit-local servers on folder, with answers to its
// questions, and what it said.
func serversFor(t *testing.T, folder, answers string) (c serversCmd, out, errs *bytes.Buffer) {
	t.Helper()
	a, out, errs := askerFor(t, "servers", answers)
	return serversCmd{asker: a, folder: folder}, out, errs
}

// keptSince is when serversFixture's oldest key was kept.
var keptSince = time.Date(2026, 3, 9, 12, 0, 0, 0, time.UTC)

// serversFixture keeps keys for three servers in a new folder: web1's, made
// a day after keptSince, and an older one kept as WEB1, which other users can
// read; db1's, kept at keptSince; and a file that holds no key. It gives the
// folder and the files of web1's keys.
func serversFixture(t *testing.T) (folder string, web1 []string) {
	t.Helper()
	folder = filepath.Join(t.TempDir(), "servers")
	for i, tt := range []struct {
		host string
		made time.Time
	}{
		{"web1", keptSince.Add(24 * time.Hour)},
		{"WEB1", keptSince.Add(time.Hour)},
		{"db1", keptSince},
	} {
		key := bytes.Repeat([]byte{byte(i + 1)}, proto.KeySize)
		if err := writeServerKey(folder, tt.host, key); err != nil {
			t.Fatal(err)
		}
		file := serverKeyFile(folder, key)
		if err := os.Chtimes(file, tt.made, tt.made); err != nil {
			t.Fatal(err)
		}
		if tt.host != "db1" {
			web1 = append(web1, file)
		}
	}
	shareWithOthers(t, web1[1])
	writeFiles(t, map[string]string{filepath.Join(folder, "0123456789abcdef.key"): "not a key\n"})
	return folder, web1
}

// redit-local servers lists each server by the name of its newest key, its
// keys in any letter case together, since the oldest was kept, and names the
// keys it cannot use; a file without a key is left out, and no folder is no
// servers (RD-99).
func TestServersList(t *testing.T) {
	t.Parallel()
	folder, web1 := serversFixture(t)
	c, out, errs := serversFor(t, folder, "")
	if status := c.run(t.Context(), nil); status != exitOK || errs.Len() > 0 {
		t.Fatalf("status %d, said %q", status, errs.String())
	}
	want := output.Servers(folder, []output.KeptServer{
		{Host: "db1", Since: keptSince, Keys: 1},
		{Host: "web1", Since: keptSince.Add(time.Hour), Keys: 1, Unusable: web1[1:]},
	})
	if got := strings.Split(
		strings.TrimSuffix(out.String(), "\n"),
		"\n",
	); !slices.Equal(
		got,
		want,
	) {
		t.Errorf("said %q,\nwant %q", got, want)
	}
	none := filepath.Join(t.TempDir(), "servers")
	c, out, _ = serversFor(t, none, "")
	if status := c.run(t.Context(), nil); status != exitOK ||
		out.String() != output.Servers(none, nil)[0]+"\n" {
		t.Errorf("no folder: status %d, said %q", status, out.String())
	}
}

// redit-local servers remove HOST asks, then deletes every key kept for
// HOST, in any letter case, and leaves the others; declined or stopped, it
// removes nothing (RD-99).
func TestServersRemove(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, answers string
		status        int
		removed       bool
		said          string
	}{
		{"agreed", "y\n", exitOK, true, output.ServerRemoved("web1", 2)},
		{"declined", "n\n", exitOK, false, output.NothingRemoved()},
		{"stopped", "y\n", exitFailed, false, output.RemoveStopped("servers")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			folder, web1 := serversFixture(t)
			c, out, errs := serversFor(t, folder, tt.answers)
			ctx, cancel := context.WithCancel(t.Context())
			if tt.name == "stopped" { // as Ctrl+C at the question
				cancel()
			}
			defer cancel()
			status := c.run(ctx, []string{"remove", "Web1"})
			said := strings.Split(strings.TrimSuffix(out.String()+errs.String(), "\n"), "\n")
			ask := output.ChangeRemoveServer(
				output.KeptServer{Host: "web1", Keys: 1, Unusable: web1[1:]},
			)
			if status != tt.status || !slices.Equal(said, []string{ask, output.Ask(), tt.said}) {
				t.Errorf("status %d, said %q", status, said)
			}
			for _, file := range web1 {
				if _, err := os.Lstat(file); errors.Is(err, os.ErrNotExist) != tt.removed {
					t.Errorf("%s: %v", file, err)
				}
			}
			if key, _, _ := findServerKey(folder, "db1"); key == nil {
				t.Error("db1's key went too")
			}
		})
	}
}

// remove refuses a host with no key kept and other arguments (RD-99).
func TestServersProblems(t *testing.T) {
	t.Parallel()
	folder, _ := serversFixture(t)
	for _, tt := range []struct {
		name string
		args []string
		said string
	}{
		{"unknown host", []string{"remove", "web9"}, output.ServerNotKept("web9")},
		{"no host", []string{"remove"}, output.ServersUsage()},
		{"other", []string{"list"}, output.ServersUsage()},
	} {
		c, out, errs := serversFor(t, folder, "y\n")
		if status := c.run(t.Context(), tt.args); status != exitFailed || out.Len() > 0 ||
			errs.String() != tt.said+"\n" {
			t.Errorf("%s: status %d, said %q and %q", tt.name, status, out.String(), errs.String())
		}
	}
}

// A key remove cannot remove is said, with whether the server can still
// open files with it, after how many were removed; one already gone counts
// as removed (RD-99).
func TestServersRemovePartly(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	gone := filepath.Join(dir, "gone.key")
	usable, unusable := filepath.Join(dir, "a.key"), filepath.Join(dir, "b.key")
	for _, folder := range []string{usable, unusable} { // a folder with a file in it cannot be removed
		writeFiles(t, map[string]string{filepath.Join(folder, "inside"): "x"})
	}
	s := keptServer{
		keys: []keptKey{
			{file: gone, key: []byte{1}}, {file: usable, key: []byte{2}}, {file: unusable},
		},
		shown: output.KeptServer{Host: "web1", Keys: 2, Unusable: []string{unusable}},
	}
	c, out, errs := serversFor(t, dir, "y\n")
	if status := c.remove(t.Context(), s); status != exitFailed {
		t.Errorf("status %d", status)
	}
	if want := output.ServerPartlyRemoved(
		"web1",
		1,
		3,
	) + "\n"; !strings.HasSuffix(
		out.String(),
		want,
	) {
		t.Errorf("said %q, want it to end %q", out.String(), want)
	}
	lines := strings.Split(strings.TrimSuffix(errs.String(), "\n"), "\n")
	if len(lines) != 2 ||
		!strings.HasPrefix(lines[0], "Problem: redit-local could not remove "+usable+" (") ||
		!strings.Contains(lines[0], "), so web1 can still open files on this computer.") ||
		!strings.HasPrefix(lines[1], "Problem: redit-local could not remove "+unusable+" (") ||
		strings.Contains(lines[1], "can still open") {
		t.Errorf("said %q", lines)
	}
}

// Once a server's key is removed, the helper opens nothing for it, and the
// next setup asks to replace the old key on the server with a new one it
// installs (RD-99).
func TestServersRemoveCutsOff(t *testing.T) {
	h := startHelper(t)
	own := bytes.Repeat([]byte{7}, proto.KeySize)
	if err := writeServerKey(h.ServerKeys, "db1", own); err != nil {
		t.Fatal(err)
	}
	c, _, errs := serversFor(t, h.ServerKeys, "yes\n")
	if status := c.run(t.Context(), []string{"remove", "db1"}); status != exitOK {
		t.Fatalf("status %d, said %q", status, errs.String())
	}
	if _, _, err := h.connect(t, own); !errors.Is(err, proto.ErrWrongKey) {
		t.Errorf("the removed key: %v, want a wrong key", err)
	}
	h.errs.next(t) // the helper's wrong-key line
}

// setup after servers remove asks to replace the server's old key, and
// installs a new one (RD-99).
func TestSetupAfterServersRemove(t *testing.T) {
	t.Parallel()
	s := newSetup(t, "y\n", &scripted{})
	s.keyText(t)
	old := bytes.Repeat([]byte{7}, proto.KeySize)
	folder := serverKeysFolder(s.KeyFile)
	if err := writeServerKey(folder, "web1", old); err != nil {
		t.Fatal(err)
	}
	c, _, errs := serversFor(t, folder, "y\n")
	if status := c.run(t.Context(), []string{"remove", "web1"}); status != exitOK {
		t.Fatalf("status %d, said %q", status, errs.String())
	}
	oldSum := core.Sum([]byte(proto.KeyText(old)))
	s.server.answers = []string{probeAnswer(oldSum, core.Sum(testProgram), core.DirPrivate), ""}
	s.Run(t.Context())
	change := output.ChangeReplaceKey("web1", ".redit/keys/pc.key")
	if !strings.Contains(s.out.String(), change+"\n") {
		t.Errorf("did not say %q in %q", change, s.out)
	}
	key, _, err := findServerKey(folder, "web1")
	if err != nil || key == nil || bytes.Equal(key, old) {
		t.Fatalf("web1's key %x, %v; want a new one", key, err)
	}
	want, _ := core.InstallScript(
		core.Install{Name: "pc", Key: []byte(proto.KeyText(key)), KeyWas: oldSum},
	)
	if len(s.server.scripts) != 2 || s.server.scripts[1] != want {
		t.Errorf("%d scripts; the install is not web1's new key", len(s.server.scripts))
	}
}

// redit-local servers is a command of Main's, on the folder beside this
// computer's key.
func TestServersCommand(t *testing.T) { // not parallel: it sets the folders' variables
	placesIn(t)
	keyFile, err := KeyFile()
	if err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if status := Main([]string{"servers"}, strings.NewReader(""), &out, &errs); status != exitOK ||
		out.String() != output.Servers(serverKeysFolder(keyFile), nil)[0]+"\n" {
		t.Errorf("status %d, said %q, %q", status, out.String(), errs.String())
	}
}

// servers remove refuses, asking nothing and removing nothing, while a
// setup for the server, in any letter case, runs (RD-101).
func TestServersRemoveRefusedDuringSetup(t *testing.T) {
	t.Parallel()
	folder, web1 := serversFixture(t)
	holdSetupLock(t, filepath.Join(filepath.Dir(folder), "key"), "WEB1")
	c, out, errs := serversFor(t, folder, "y\n")
	if status := c.run(
		t.Context(),
		[]string{"remove", "web1"},
	); status != exitFailed ||
		out.Len() > 0 ||
		errs.String() != output.ServerLockHeld("web1")+"\n" {
		t.Errorf("status %d, said %q and %q", status, out.String(), errs.String())
	}
	for _, file := range web1 {
		if _, err := os.Lstat(file); err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
}

// While servers remove asks, it holds the server's setup lock, so a setup
// started meanwhile waits; it lets the lock go once it ends (RD-101).
func TestServersRemoveHoldsTheLock(t *testing.T) {
	t.Parallel()
	folder, _ := serversFixture(t)
	answers, typed := io.Pipe()
	t.Cleanup(func() { _ = typed.Close() })
	var out testutil.Buffer
	c := serversCmd{asker: newAsker("servers", answers, &out, new(bytes.Buffer)), folder: folder}
	t.Cleanup(c.reader.stop)
	done := make(chan int, 1)
	go func() { done <- c.run(t.Context(), []string{"remove", "web1"}) }()
	// Polled: nothing signals when the question has been said.
	if !testutil.Eventually(
		10*time.Second,
		func() bool { return strings.Contains(out.String(), output.Ask()) },
	) {
		t.Fatalf("never asked; said %q", out.String())
	}
	// A setup for the server started now waits; stopped at once, it says so
	// and gives up, so the test never waits.
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	var said strings.Builder
	setup := &Setup{Host: "WEB1", KeyFile: filepath.Join(filepath.Dir(folder), "key"), Out: &said}
	if release, ok := setup.lockServer(stopped); ok {
		release()
		t.Error("a setup during the question took the lock")
	}
	if want := output.SetupWaiting(
		"WEB1",
	) + "\n" + output.SetupStopped(
		"WEB1",
	) + "\n"; said.String() != want {
		t.Errorf("the setup said %q, want %q", said.String(), want)
	}
	lock := setupLockFile(folder, "web1")
	_, _ = typed.Write([]byte("y\n"))
	if status := <-done; status != exitOK {
		t.Errorf("status %d", status)
	}
	release, err := lockAt(lock, false)
	if err != nil {
		t.Fatalf("after remove: %v", err)
	}
	release()
}

// A setup lock servers remove cannot take is said, naming it, and nothing
// is removed (RD-101).
func TestServersRemoveLockFails(t *testing.T) {
	t.Parallel()
	folder, web1 := serversFixture(t)
	lock := setupLockFile(folder, "web1")
	blockLockFile(t, lock)
	c, out, errs := serversFor(t, folder, "y\n")
	want := "Problem: redit-local could not lock " + lock + " ("
	if status := c.run(
		t.Context(),
		[]string{"remove", "web1"},
	); status != exitFailed ||
		out.Len() > 0 ||
		!strings.HasPrefix(errs.String(), want) {
		t.Errorf(
			"status %d, said %q and %q, want it to start %q",
			status,
			out.String(),
			errs.String(),
			want,
		)
	}
	for _, file := range web1 {
		if _, err := os.Lstat(file); err != nil {
			t.Errorf("%s went: %v", file, err)
		}
	}
}
