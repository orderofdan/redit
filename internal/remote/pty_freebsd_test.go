package remote

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// getTermios is the request that reads a terminal's settings.
const getTermios = unix.TIOCGETA

// openMaster opens a pseudo-terminal's master with FreeBSD's posix_openpt
// system call, whose slave needs no grant or unlock, and names the slave by
// its number, as ptsname does (RD-54). The master is non-blocking, so closing
// it ends a read that waits on it, as with the other systems' /dev/ptmx.
func openMaster() (master *os.File, slave string, err error) {
	fd, _, errno := unix.Syscall(unix.SYS_POSIX_OPENPT, unix.O_RDWR|unix.O_NOCTTY, 0, 0)
	if errno != 0 {
		return nil, "", errno
	}
	if blockErr := unix.SetNonblock(int(fd), true); blockErr != nil {
		_ = unix.Close(int(fd))
		return nil, "", blockErr
	}
	master = os.NewFile(fd, "ptmx")
	var n int
	err = withFD(master, func(fd int) error {
		var numberErr error
		n, numberErr = unix.IoctlGetInt(fd, unix.TIOCGPTN)
		return numberErr
	})
	if err != nil {
		_ = master.Close()
		return nil, "", err
	}
	return master, fmt.Sprintf("/dev/pts/%d", n), nil
}
