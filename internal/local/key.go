package local

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// KeyFile is this computer's key, beside the sessions folder in redit-local's
// own data folder, which is private to the user and does not roam with a
// Windows profile (decision 0008, Update 2026-12-19).
func KeyFile() (string, error) {
	root, err := SessionsRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(root), "key"), nil
}

// errKeyNotPrivate is this computer's key with an access list or mode that
// lets other users read it.
var errKeyNotPrivate = errors.New("other users can read it")

// A KeyError is a key the helper cannot use.
type KeyError struct {
	File string
	Err  error
}

func (e *KeyError) Error() string { return fmt.Sprintf("read the key %s: %v", e.File, e.Err) }

func (e *KeyError) Unwrap() error { return e.Err }

// Problem is the line redit-local prints for a key it cannot use.
func (e *KeyError) Problem() string {
	switch {
	case errors.Is(e.Err, fs.ErrNotExist):
		return output.LocalKeyMissing(e.File)
	case errors.Is(e.Err, errKeyNotPrivate):
		return output.LocalKeyNotPrivate(e.File)
	}
	return output.LocalKeyNotValid(e.File, e.Err)
}

// CreateKey makes this computer's key: 32 random bytes, written as 64
// hexadecimal digits in a new file only the user can read. It fails when the
// file exists, so a key is never replaced.
func CreateKey(file string) ([]byte, error) {
	key := make([]byte, proto.KeySize)
	_, _ = rand.Read(key) // crypto/rand.Read never fails
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return nil, fmt.Errorf("make the folder for the key: %w", err)
	}
	if err := writePrivateFile(file, []byte(hex.EncodeToString(key)+"\n")); err != nil {
		return nil, err
	}
	return key, nil
}

// writeAndClose writes content to a new file, syncs and closes it, and
// removes it when any of that fails, so no half file is left.
func writeAndClose(f *os.File, content []byte) error {
	err := writeSyncClose(f, content)
	if err != nil {
		_ = os.Remove(f.Name()) // the error that matters is the write's
	}
	return err
}

// writeSyncClose writes content to an open file, syncs and closes it.
func writeSyncClose(f *os.File, content []byte) error {
	_, err := f.Write(content)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", f.Name(), err)
	}
	return nil
}

// ReadKey reads this computer's key, as setup writes it, and refuses one
// other users can read: as redit refuses such a key on the server, and ssh a
// private key, since another program could have copied it.
func ReadKey(file string) ([]byte, error) {
	key, shared, err := readKey(file)
	switch {
	case err != nil:
		return nil, &KeyError{File: file, Err: err}
	case shared:
		return nil, &KeyError{File: file, Err: errKeyNotPrivate}
	}
	return key, nil
}

// maxKeyFile is more than a key file holds: 64 digits and a line end.
const maxKeyFile = 1024

// errKeyNotFile is a key path that is not a plain file, such as a folder or
// a pipe, which reading could hang on.
var errKeyNotFile = errors.New("it is not a file")

// readKey reads the key through one open file, which must be a plain file,
// at most maxKeyFile bytes of it, and says whether others may use that
// file. The stop command takes the key without that last check, since its
// stop file is what proves it is this computer's (decision 0010).
func readKey(file string) (key []byte, shared bool, err error) {
	info, err := os.Lstat(file)
	switch {
	case err != nil:
		return nil, false, err //nolint:wrapcheck // KeyError names the file.
	case !info.Mode().IsRegular():
		return nil, false, errKeyNotFile
	}
	f, err := os.Open(file) //nolint:gosec // G304: the key in redit-local's own folder.
	if err != nil {
		return nil, false, err //nolint:wrapcheck // as above.
	}
	defer f.Close() //nolint:errcheck // read only.
	text, err := io.ReadAll(io.LimitReader(f, maxKeyFile))
	if err != nil {
		return nil, false, err //nolint:wrapcheck // as above.
	}
	if key, err = proto.ParseKey(text); err != nil {
		return nil, false, err
	}
	shared, err = sharedWithOthers(f)
	return key, shared, err
}
