package remote

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/orderofdan/redit/internal/proto"
)

// Places are the folders redit uses on the server (decision 0008): where the
// forwarded sockets are, in the order they are tried, where each computer's
// key is, and where copies of originals are kept while a file is written.
type Places struct {
	SocketDirs []string
	Keys       string
	Copies     string
}

// UserPlaces are the places of the user running redit: sockets in
// /run/user/UID and ~/.redit, keys in ~/.redit/keys and copies in
// ~/.redit/copies. The home folder comes from the user database, not from
// HOME, which sudo may keep from the user who ran it: under sudo, these are
// root's places, and redit never makes folders owned by root in another
// user's home (.claude/rules/safety.md).
func UserPlaces() (Places, error) {
	uid := strconv.Itoa(os.Getuid())
	home, err := homeOf(uid, user.LookupId, os.Getenv("HOME"))
	if err != nil {
		return Places{}, err
	}
	base := filepath.Join(home, ".redit")
	return Places{
		SocketDirs: []string{"/run/user/" + uid, base},
		Keys:       filepath.Join(base, "keys"),
		Copies:     filepath.Join(base, "copies"),
	}, nil
}

// ErrNoHome is a user whose home folder redit cannot find.
var ErrNoHome = errors.New("no home folder")

// homeOf finds a user's home folder in the user database. A release build
// reads only /etc/passwd, which does not list users from LDAP or SSSD; for
// them HOME is used, but only when it is a real folder the user owns.
func homeOf(uid string, lookup func(string) (*user.User, error), home string) (string, error) {
	if me, err := lookup(uid); err == nil {
		return me.HomeDir, nil
	}
	if home == "" {
		return "", ErrNoHome
	}
	//nolint:gosec // G703: HOME is checked here, not trusted: a real folder the user owns.
	info, err := os.Lstat(home)
	if err != nil || !info.IsDir() || !ownedByMe(info) {
		return "", ErrNoHome
	}
	return home, nil
}

// KeyError is a computer's key that redit cannot use.
type KeyError struct {
	File string
	Err  error
}

func (e *KeyError) Error() string {
	return "the key " + e.File + " cannot be used: " + e.Err.Error()
}

func (e *KeyError) Unwrap() error {
	return e.Err
}

// errKeyNotPrivate is a key file that other users can reach, and
// errKeyNotYours one that belongs to another user.
var (
	errKeyNotPrivate = errors.New("other users can reach it")
	errKeyNotYours   = errors.New("it belongs to another user")
)

// readKey reads a computer's key: 64 hexadecimal digits in a file of the
// user's that no one else can reach, as OpenSSH insists for private keys.
func readKey(file string) ([]byte, error) {
	info, err := os.Stat(file)
	if err != nil {
		return nil, &KeyError{File: file, Err: err}
	}
	if !ownedByMe(info) {
		return nil, &KeyError{File: file, Err: errKeyNotYours}
	}
	if !private(info) {
		return nil, &KeyError{File: file, Err: errKeyNotPrivate}
	}
	text, err := os.ReadFile(file) //nolint:gosec // G304: a key in redit's own folder.
	if err != nil {
		return nil, &KeyError{File: file, Err: err}
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(text)))
	if err != nil || len(key) != proto.KeySize {
		return nil, &KeyError{
			File: file,
			Err:  fmt.Errorf("it does not hold %d hexadecimal digits", 2*proto.KeySize),
		}
	}
	return key, nil
}
