package remote

import (
	"errors"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"

	"github.com/orderofdan/redit/internal/core"

	"github.com/orderofdan/redit/internal/proto"
)

// Places are the folders redit uses on the server (decision 0008): where the
// forwarded sockets are, in the order they are tried, where each computer's
// key is, and where copies of originals are kept while a file is written; and
// Owner, the ID of the user whose sockets and keys they are, which is the
// user running redit, or under sudo the user who ran sudo.
type Places struct {
	SocketDirs []string
	Keys       string
	Copies     string
	Owner      int
	// Installed is the redit setup installs, in the owner's home, which a
	// copy such as /usr/local/bin/redit is updated from (RD-31).
	Installed string
}

// UserPlaces are the places of the user running redit: sockets in
// /run/user/UID and ~/.redit, keys in ~/.redit/keys and copies in
// ~/.redit/copies. The home folder comes from the user database, not from
// HOME, which sudo may keep from the user who ran it. Run as root through
// sudo, as sudo visudo and sudo systemctl edit run their editor, the sockets
// and keys are those of the user SUDO_UID names, whose SSH connection the
// sockets come from (placesFor).
func UserPlaces() (Places, error) {
	return placesFor(os.Getuid(), os.Getenv("SUDO_UID"), lookupUser, os.Getenv("HOME"))
}

// placesFor gives the places for a user, home for HOME, and sudoUID for the
// SUDO_UID variable. It takes SUDO_UID only when that user is root, and only
// for a user other than root that the user database knows: sudo sets it, and
// only root can reach another user's sockets. The copies stay in the running
// user's own folder, so redit never makes a folder owned by root in another
// user's home (.claude/rules/safety.md). Otherwise SUDO_UID is ignored, and
// the places are the running user's.
func placesFor(
	uid int,
	sudoUID string,
	lookup func(string) (*user.User, error),
	home string,
) (Places, error) {
	own, err := homeOf(strconv.Itoa(uid), lookup, home)
	if err != nil {
		return Places{}, err
	}
	owner, ownerHome := uid, own
	if id, err := strconv.Atoi(sudoUID); uid == 0 && err == nil && id > 0 {
		if sudoer, err := lookup(strconv.Itoa(id)); err == nil && sudoer.HomeDir != "" {
			owner, ownerHome = id, sudoer.HomeDir
		}
	}
	return Places{
		SocketDirs: []string{
			core.RunUserDir(owner),
			filepath.Join(ownerHome, core.ServerReditDir),
		},
		Keys:      filepath.Join(ownerHome, core.ServerKeysDir),
		Copies:    filepath.Join(own, core.ServerCopiesDir),
		Owner:     owner,
		Installed: core.InstalledRedit(ownerHome),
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
	errKeyNotFile    = errors.New("it is not a plain file")
)

// readKey reads a computer's key: 64 hexadecimal digits in a file of the
// owner's, the user whose places these are, that no one else can reach, as
// OpenSSH insists for private keys. It reads through one open file, which it
// checks, rather than by name: under sudo, root reads it in a folder the user
// controls, where a link or a pipe put in its place must lead nowhere.
func readKey(file string, owner int) ([]byte, error) {
	f, err := openKey(file)
	if err != nil {
		return nil, &KeyError{File: file, Err: err}
	}
	defer f.Close() //nolint:errcheck // read only.
	info, err := f.Stat()
	switch {
	case err != nil:
		return nil, &KeyError{File: file, Err: err}
	case !info.Mode().IsRegular():
		return nil, &KeyError{File: file, Err: errKeyNotFile}
	case !ownedBy(info, owner):
		return nil, &KeyError{File: file, Err: errKeyNotYours}
	case !private(info):
		return nil, &KeyError{File: file, Err: errKeyNotPrivate}
	}
	text, err := io.ReadAll(io.LimitReader(f, maxKeyFile))
	if err != nil {
		return nil, &KeyError{File: file, Err: err}
	}
	key, err := proto.ParseKey(text)
	if err != nil {
		return nil, &KeyError{File: file, Err: err}
	}
	return key, nil
}

// maxKeyFile is more than a key file holds: 64 digits and a line end.
const maxKeyFile = 1024
