//go:build !windows

package local

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/locks"
)

// lockOpen takes an exclusive lock on an open file, waiting for it or not:
// errLockHeld when another process holds it, or may, and wait is false;
// errNoLocks on a file system that takes none (locks.Classify, RD-93).
func lockOpen(f *os.File, wait bool) error {
	how := unix.LOCK_EX
	if !wait {
		how |= unix.LOCK_NB
	}
	err := unix.Flock(int(f.Fd()), how)
	for wait && errors.Is(err, unix.EINTR) {
		err = unix.Flock(int(f.Fd()), how)
	}
	switch locks.Classify(err) {
	case locks.None:
		return nil
	case locks.Held, locks.MaybeHeld:
		return errLockHeld
	case locks.NoLocks:
		return errNoLocks
	case locks.Failed:
	}
	return err //nolint:wrapcheck // the caller names the file.
}

// unlockOpen lets go of the lock on an open file before it is closed.
func unlockOpen(f *os.File) {
	_ = unix.Flock(int(f.Fd()), unix.LOCK_UN)
}

// openLockFile opens a lock file, making it readable only by its owner when
// there is none.
func openLockFile(file string) (*os.File, error) {
	//nolint:gosec // G304: redit-local's own lock file, in its sessions or servers folder.
	f, err := os.OpenFile(file, os.O_CREATE|os.O_RDWR, 0o600)
	return f, err //nolint:wrapcheck // the caller names the file.
}
