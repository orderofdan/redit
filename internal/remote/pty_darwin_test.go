package remote

import (
	"bytes"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// getTermios is the request that reads a terminal's settings.
const getTermios = unix.TIOCGETA

// openMaster opens a pseudo-terminal's master through /dev/ptmx, grants and
// unlocks its slave, and asks its name, as macOS's posix_openpt, grantpt,
// unlockpt and ptsname do (RD-54).
func openMaster() (master *os.File, slave string, err error) {
	master, err = os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, "", err
	}
	var name [128]byte // TIOCPTYGNAME fills 128 bytes
	err = withFD(master, func(fd int) error {
		for _, req := range []uint{unix.TIOCPTYGRANT, unix.TIOCPTYUNLK} {
			if reqErr := unix.IoctlSetInt(fd, req, 0); reqErr != nil {
				return reqErr
			}
		}
		//nolint:gosec,staticcheck // G103, SA1019: x/sys has no call for TIOCPTYGNAME, which fills a buffer.
		_, _, errno := unix.Syscall(
			unix.SYS_IOCTL,
			uintptr(fd),
			unix.TIOCPTYGNAME,
			uintptr(unsafe.Pointer(&name[0])),
		)
		if errno != 0 {
			return errno
		}
		return nil
	})
	if err != nil {
		_ = master.Close()
		return nil, "", err
	}
	end := bytes.IndexByte(name[:], 0)
	if end < 0 {
		end = len(name)
	}
	return master, string(name[:end]), nil
}
