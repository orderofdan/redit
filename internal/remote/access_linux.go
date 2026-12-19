package remote

import (
	"io/fs"

	"golang.org/x/sys/unix"
)

// writable checks, before anything is sent, that the user may write a file,
// so a file such as /etc/hosts gets the sudoedit hint at once rather than
// after the edit.
func writable(file string) error {
	if err := unix.Access(file, unix.W_OK); err != nil {
		return &fs.PathError{Op: "access", Path: file, Err: err}
	}
	return nil
}
