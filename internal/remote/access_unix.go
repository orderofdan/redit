//go:build linux || darwin || freebsd

package remote

import (
	"io/fs"

	"golang.org/x/sys/unix"
)

// writable checks, before anything is sent, that the user may write a file,
// so a file such as /etc/hosts gets the sudoedit hint at once rather than
// after the edit.
func writable(file string) error {
	return access(file, unix.W_OK)
}

// mayCreateIn checks that the user may create a file in a folder, which
// needs both writing and searching it.
func mayCreateIn(dir string) error {
	return access(dir, unix.W_OK|unix.X_OK)
}

func access(file string, mode uint32) error {
	if err := unix.Access(file, mode); err != nil {
		return &fs.PathError{Op: "access", Path: file, Err: err}
	}
	return nil
}
