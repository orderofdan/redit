//go:build unix

package remote

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
)

// ownedByMe says whether the user running redit owns a file. Under sudo the
// copies folder could otherwise be someone else's, or lead elsewhere.
func ownedByMe(info fs.FileInfo) bool {
	return ownedBy(info, os.Getuid())
}

// ownedBy says whether the user with that ID owns a file.
func ownedBy(info fs.FileInfo, uid int) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == uid
}

// openKey opens a key file without following a link or waiting on a pipe; a
// link is errKeyNotFile. Linux and macOS refuse a link with ELOOP, FreeBSD
// with EMLINK, which an open gives for nothing else (RD-52.3).
func openKey(file string) (*os.File, error) {
	//nolint:gosec // G304: a key in redit's own folder, checked once open.
	f, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) || errors.Is(err, syscall.EMLINK) {
		return nil, errKeyNotFile
	}
	return f, err //nolint:wrapcheck // readKey wraps it in a KeyError.
}

// noFollow makes an open refuse a link: a New file that appeared meanwhile is
// never written through one.
const noFollow = syscall.O_NOFOLLOW

// private says whether only its owner can read a file.
func private(info fs.FileInfo) bool {
	return info.Mode().Perm()&0o077 == 0
}
