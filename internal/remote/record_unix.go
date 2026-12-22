//go:build unix

package remote

import (
	"io/fs"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// lockFile takes the lock on a record: waiting for it, for a record redit
// just made, which a run that looks may hold for a moment; without waiting
// otherwise, since a record another redit holds is a write in progress.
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
		lockErr = unix.Flock(int(fd), how)
	}); err != nil {
		return err //nolint:wrapcheck // as above.
	}
	return lockErr //nolint:wrapcheck // as above.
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
