//go:build unix

package remote

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/orderofdan/redit/internal/core"
)

// The places come from the user database, not from HOME, which sudo may keep.
func TestUserPlacesIgnoresHome(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SUDO_UID", "") // a test run under sudo is not about sudo
	me, err := user.LookupId(strconv.Itoa(os.Getuid()))
	if err != nil {
		t.Skipf("no user database entry: %v", err)
	}
	places, err := UserPlaces()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(me.HomeDir, ".redit", "keys"); places.Keys != want {
		t.Errorf("keys in %s, want %s", places.Keys, want)
	}
}

// Without an entry in the user database, HOME is used only when it is a real
// folder the user owns.
func TestHomeOf(t *testing.T) {
	t.Parallel()
	noEntry := func(string) (*user.User, error) { return nil, user.UnknownUserIdError(1) }
	folder := t.TempDir()
	file := filepath.Join(folder, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if home, err := homeOf(
		"1",
		func(string) (*user.User, error) { return &user.User{HomeDir: "/home/u"}, nil },
		folder,
	); err != nil ||
		home != "/home/u" {
		t.Errorf("from the database: %q, %v", home, err)
	}
	if home, err := homeOf("1", noEntry, folder); err != nil || home != folder {
		t.Errorf("from HOME: %q, %v", home, err)
	}
	for _, bad := range []string{"", file, filepath.Join(folder, "missing")} {
		if _, err := homeOf("1", noEntry, bad); !errors.Is(err, ErrNoHome) {
			t.Errorf("HOME %q: error %v, want ErrNoHome", bad, err)
		}
	}
}

// A key others can read is refused.
func TestReadKeyNotPrivate(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "pc.key")
	if err := os.WriteFile(file, []byte(strings.Repeat("00", 32)), 0o600); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: the key must be too open here.
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey(file, os.Getuid()); !errors.Is(err, errKeyNotPrivate) {
		t.Errorf("error %v, want errKeyNotPrivate", err)
	}
}

// A key is the places' owner's: under sudo, root reads the key of the user
// who ran sudo, and a key of anyone else is refused.
func TestReadKeyOwner(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "pc.key")
	if err := os.WriteFile(file, []byte(strings.Repeat("00", 32)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey(file, os.Getuid()); err != nil {
		t.Errorf("the owner's key: %v", err)
	}
	if _, err := readKey(file, os.Getuid()+1); !errors.Is(err, errKeyNotYours) {
		t.Errorf("another user's key: error %v, want errKeyNotYours", err)
	}
}

// A key that is a link or a pipe is refused at once: under sudo, root reads it
// in a folder the user controls, and must neither follow the link nor wait.
func TestReadKeyNotAFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain.key")
	if err := os.WriteFile(plain, []byte(strings.Repeat("00", 32)), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.key")
	if err := os.Symlink(plain, link); err != nil {
		t.Fatal(err)
	}
	pipe := filepath.Join(dir, "pipe.key")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{link, pipe} {
		if _, err := readKey(file, os.Getuid()); !errors.Is(err, errKeyNotFile) {
			t.Errorf("%s: error %v, want errKeyNotFile", filepath.Base(file), err)
		}
	}
}

// Run as root with SUDO_UID naming a user, the sockets and keys are that
// user's and the copies root's own; SUDO_UID is ignored for anyone but root,
// for root itself, and for a value that names no user.
func TestPlacesFor(t *testing.T) {
	t.Parallel()
	users := map[string]string{"0": "/root", "1000": "/home/bob", "1001": "/home/eve", "1002": ""}
	lookup := func(uid string) (*user.User, error) {
		if home, ok := users[uid]; ok {
			return &user.User{Uid: uid, HomeDir: home}, nil
		}
		return nil, user.UnknownUserIdError(0)
	}
	own := func(uid int, home string) Places {
		return Places{
			SocketDirs: []string{"/run/user/" + strconv.Itoa(uid), home + "/.redit"},
			Keys:       home + "/.redit/keys",
			Copies:     home + "/.redit/copies",
			Owner:      uid,
			Installed:  home + "/.local/bin/redit",
		}
	}
	sudo := Places{
		SocketDirs: []string{"/run/user/1000", "/home/bob/.redit"},
		Keys:       "/home/bob/.redit/keys",
		Copies:     "/root/.redit/copies",
		Owner:      1000,
		Installed:  "/home/bob/.local/bin/redit",
	}
	tests := []struct {
		name    string
		uid     int
		sudoUID string
		want    Places
	}{
		{"a user", 1000, "", own(1000, "/home/bob")},
		{"a user with SUDO_UID", 1001, "1000", own(1001, "/home/eve")},
		{"root", 0, "", own(0, "/root")},
		{"root through sudo", 0, "1000", sudo},
		{"root, SUDO_UID root", 0, "0", own(0, "/root")},
		{"root, SUDO_UID not a number", 0, "bob", own(0, "/root")},
		{"root, SUDO_UID no user", 0, "4242", own(0, "/root")},
		{"root, SUDO_UID with no home", 0, "1002", own(0, "/root")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := placesFor(tt.uid, tt.sudoUID, lookup, "")
			if err != nil || fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("got %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}

// redit looks for a computer's key and socket where setup puts them: the key
// at setup's path below the home folder, and the socket in setup's folder
// for it, with or without /run/user.
func TestPlacesMatchSetup(t *testing.T) {
	t.Parallel()
	const home = "/home/bob"
	lookup := func(uid string) (*user.User, error) { return &user.User{Uid: uid, HomeDir: home}, nil }
	places, err := placesFor(1000, "", lookup, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := filepath.Join(
		places.Keys,
		core.KeyFileName("pc"),
	), home+"/"+core.ServerKey("pc"); got != want {
		t.Errorf("redit reads the key at %s, setup writes it at %s", got, want)
	}
	for _, runUser := range []bool{true, false} {
		dir := core.SocketDir(core.Probe{UID: 1000, Home: home, RunUser: runUser})
		if !slices.Contains(places.SocketDirs, dir) {
			t.Errorf("setup puts the socket in %s, redit looks in %q", dir, places.SocketDirs)
		}
	}
}
