package local

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// lockOpen takes an exclusive lock on an open file, waiting for it or not:
// errLockHeld when another process holds it and wait is false; errNoLocks on
// a file system that takes none, as some network shares (RD-93).
func lockOpen(f *os.File, wait bool) error {
	flags := uint32(windows.LOCKFILE_EXCLUSIVE_LOCK)
	if !wait {
		flags |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	err := windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 1, 0, new(windows.Overlapped))
	switch {
	case errors.Is(err, windows.ERROR_LOCK_VIOLATION):
		return errLockHeld
	case errors.Is(err, windows.ERROR_NOT_SUPPORTED),
		errors.Is(err, windows.ERROR_INVALID_FUNCTION):
		return errNoLocks
	}
	return err //nolint:wrapcheck // the caller names the file.
}

// unlockOpen lets go of the lock on an open file before it is closed, as
// Windows may keep it for a moment after the close otherwise.
func unlockOpen(f *os.File) {
	_ = windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, new(windows.Overlapped))
}

// openLockFile opens a lock file, making it with the access list of
// writePrivateFile when there is none; LockFileEx needs read or write access,
// which the log's append-only open does not have.
func openLockFile(file string) (*os.File, error) {
	return createPrivate(
		file,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		windows.OPEN_ALWAYS,
	)
}
