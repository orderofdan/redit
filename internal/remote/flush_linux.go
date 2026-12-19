package remote

import "golang.org/x/sys/unix"

// discardInput drops keys typed before the prompt, which the terminal holds
// until they are read. A terminal that cannot drop them still works; at worst
// a key typed early answers, which is why this is tried at all.
func discardInput(fd int) {
	_ = unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH)
}
