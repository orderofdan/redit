package local

import (
	"errors"
	"fmt"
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

// A KeyError is a key the helper cannot use.
type KeyError struct {
	File string
	Err  error
}

func (e *KeyError) Error() string { return fmt.Sprintf("read the key %s: %v", e.File, e.Err) }

func (e *KeyError) Unwrap() error { return e.Err }

// Problem is the line redit-local prints for a key it cannot use.
func (e *KeyError) Problem() string {
	if errors.Is(e.Err, fs.ErrNotExist) {
		return output.LocalKeyMissing(e.File)
	}
	return output.LocalKeyNotValid(e.File, e.Err)
}

// ReadKey reads this computer's key, as setup writes it.
func ReadKey(file string) ([]byte, error) {
	text, err := os.ReadFile(file) //nolint:gosec // G304: the key in redit-local's own folder.
	if err != nil {
		return nil, &KeyError{File: file, Err: err}
	}
	key, err := proto.ParseKey(text)
	if err != nil {
		return nil, &KeyError{File: file, Err: err}
	}
	return key, nil
}
