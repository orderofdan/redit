//go:build unix

package remote

import (
	"io/fs"
	"os"
	"syscall"
)

// ownedByMe says whether the user running redit owns a file. Under sudo the
// copies folder could otherwise be someone else's, or lead elsewhere.
func ownedByMe(info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid()
}

// private says whether only its owner can read a file.
func private(info fs.FileInfo) bool {
	return info.Mode().Perm()&0o077 == 0
}
