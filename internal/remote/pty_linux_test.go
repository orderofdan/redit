package remote

import (
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// getTermios is the request that reads a terminal's settings.
const getTermios = unix.TCGETS

// openMaster opens a pseudo-terminal's master through /dev/ptmx, unlocks its
// slave, and names it by its number.
func openMaster() (master *os.File, slave string, err error) {
	master, err = os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, "", err
	}
	var n int
	err = withFD(master, func(fd int) error {
		if unlockErr := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); unlockErr != nil {
			return unlockErr
		}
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
