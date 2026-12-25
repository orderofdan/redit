package local

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// errLockHeld is a lock another process holds.
var errLockHeld = errors.New("another process holds the lock")

// errNoLocks is a file system that takes no locks, where redit-local goes
// on without them, as it did before RD-93.
var errNoLocks = errors.New("the file system takes no locks")

// The lock files in the sessions folder, whose names no session folder has
// (RD-93): runLock, held while a redit-local run lasts, so only one serves
// the folder; changeLock, held while old folders are removed or redit-local
// sessions opens one again or removes some, so the hourly cleanup never
// removes a session that is being opened again.
const (
	runLock    = ".run.lock"
	changeLock = ".change.lock"
)

// A lockError is a lock file that could not be opened or locked, for
// another reason than a lock held.
type lockError struct {
	file string
	err  error
}

func (e *lockError) Error() string { return "lock " + e.file + ": " + e.err.Error() }

func (e *lockError) Unwrap() error { return e.err }

// lockCause is the cause of a lockError, for a line that names the file
// itself; any other error as it is.
func lockCause(err error) error {
	if le, ok := errors.AsType[*lockError](err); ok {
		return le.err
	}
	return err
}

// lockSessions takes the lock named in the sessions folder root, making the
// folder, private to the user, when it is not there (lockAt).
func lockSessions(root, name string, wait bool) (func(), error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("make %s: %w", root, err)
	}
	return lockAt(filepath.Join(root, name), wait)
}

// lockAt takes the lock on file, making it, private to the user, when it is
// not there; it gives the function that lets the lock go, or errLockHeld
// when wait is false and another process holds it. On a file system that
// takes no locks it goes on without one.
func lockAt(file string, wait bool) (func(), error) {
	f, err := openLockFile(file)
	if err != nil {
		return nil, &lockError{file: file, err: err}
	}
	switch err := lockOpen(f, wait); {
	case errors.Is(err, errNoLocks):
		_ = f.Close()
		return func() {}, nil
	case errors.Is(err, errLockHeld):
		_ = f.Close()
		return nil, errLockHeld
	case err != nil:
		_ = f.Close()
		return nil, &lockError{file: file, err: err}
	}
	return func() {
		unlockOpen(f)
		_ = f.Close()
	}, nil
}
