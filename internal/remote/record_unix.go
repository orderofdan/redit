//go:build unix

package remote

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// lockFile takes the lock on a record: waiting for it, for a record redit
// just made, which a run that looks may hold for a moment; without waiting
// otherwise, since a record another redit holds is a write in progress.
//
// A lock on NFS, SMB or FUSE waits for the server even without waiting for
// another holder, and a signal can end that wait: a lock that waits is tried
// again then, while one that does not is taken as held, so prepareAll looks
// at stop, as redit's own signals end a write, before it tries again. The
// answer is lockResult's (RD-77).
func lockFile(f *os.File, wait bool) error {
	how := unix.LOCK_EX
	if !wait {
		how |= unix.LOCK_NB
	}
	conn, err := f.SyscallConn()
	if err != nil {
		return err //nolint:wrapcheck // the caller says what it was doing.
	}
	var lockErr error
	if err := conn.Control(func(fd uintptr) {
		lockErr = flock(int(fd), how)
		for wait && errors.Is(lockErr, syscall.EINTR) {
			lockErr = flock(int(fd), how)
		}
	}); err != nil {
		return err //nolint:wrapcheck // as above.
	}
	return lockResult(lockErr)
}

// flock is unix.Flock; only tests replace it, to give the errors other file
// systems give.
var flock = unix.Flock

// lockResult says what a flock error means (docs/research/flock-errors.md):
// errLocked for a lock another holds; errLocked wrapping the error for one
// that may be held, which SMB reports as EACCES or, on FreeBSD, EDEADLK, and
// for a signal that ended the wait, so a lasting one is said with its reason;
// errNoLocks for a file system that takes no locks, ENOLCK, ENOTSUP,
// EOPNOTSUPP or ENOSYS; nil for none; and any other error as it is, a real
// failure (RD-77).
func lockResult(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, syscall.EWOULDBLOCK):
		return errLocked
	case errors.Is(err, syscall.EACCES),
		errors.Is(err, syscall.EDEADLK),
		errors.Is(err, syscall.EINTR):
		return fmt.Errorf("%w (%w)", errLocked, err)
	case errors.Is(err, errors.ErrUnsupported), errors.Is(err, syscall.ENOLCK):
		return errNoLocks
	}
	return err
}

// fileID is a file's device and inode, which name it while it lives.
func fileID(info fs.FileInfo) (dev, inode uint64) {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return bits(st.Dev), st.Ino
	}
	return 0, 0
}

// bits is a device number as 64 bits: uint64 on Linux, int32 on macOS, where
// only its bits matter, as it is only compared.
func bits[T int32 | uint64](v T) uint64 {
	return uint64(v)
}

// syncFolder makes a name made or removed in a folder last a power cut.
func syncFolder(dir string) {
	d, err := os.Open(dir) //nolint:gosec // G304: redit's own copies folder.
	if err != nil {
		return // the name stays as the file system keeps it; the record says the rest
	}
	_ = d.Sync()
	_ = d.Close()
}
