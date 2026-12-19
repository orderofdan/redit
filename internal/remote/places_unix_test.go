//go:build unix

package remote

import (
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The places come from the user database, not from HOME, which sudo may keep.
func TestUserPlacesIgnoresHome(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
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
	if _, err := readKey(file); !errors.Is(err, errKeyNotPrivate) {
		t.Errorf("error %v, want errKeyNotPrivate", err)
	}
}
