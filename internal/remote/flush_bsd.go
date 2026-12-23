//go:build darwin || freebsd

package remote

import "golang.org/x/sys/unix"

// fread is FREAD from sys/fcntl.h, which x/sys does not define: TIOCFLUSH
// with it drops what the terminal holds for reading.
const fread = 1

// discardInput drops keys typed before the prompt, as on Linux.
func discardInput(fd int) {
	_ = unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, fread)
}
