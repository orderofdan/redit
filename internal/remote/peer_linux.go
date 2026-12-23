package remote

import (
	"os"
	"strconv"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/core"
)

// peerPIDOf is the listening process that SO_PEERCRED names, as it was when
// it called listen.
func peerPIDOf(fd int) (int, error) {
	cred, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil {
		return 0, err //nolint:wrapcheck // read only as no answer.
	}
	return int(cred.Pid), nil
}

// parentOf reads a process's parent ID from /proc, which every user can read.
func parentOf(pid int) (int, bool) {
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, false
	}
	return core.ParentOf(string(stat))
}
