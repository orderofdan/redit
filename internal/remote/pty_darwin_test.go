package remote

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"
)

// openMaster opens a pseudo-terminal's master through /dev/ptmx, and grants
// and unlocks its slave, as macOS's posix_openpt, grantpt and unlockpt do
// (RD-54).
func openMaster(t *testing.T) *os.File {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pseudo-terminals: %v", err)
	}
	t.Cleanup(func() { _ = master.Close() })
	err = withFD(master, func(fd int) error {
		for _, req := range []uint{unix.TIOCPTYGRANT, unix.TIOCPTYUNLK} {
			if reqErr := unix.IoctlSetInt(fd, req, 0); reqErr != nil {
				return reqErr
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return master
}

// slaveName asks a pseudo-terminal's master for its slave's name, as macOS's
// ptsname does.
func slaveName(t *testing.T, master *os.File) string {
	t.Helper()
	var name [128]byte // TIOCPTYGNAME fills 128 bytes
	err := withFD(master, func(fd int) error {
		// x/sys keeps its ioctl with a pointer unexported, so this test traps
		// directly rather than through libSystem, which macOS keeps working
		// for ioctl; the request's number, with its size, is fixed.
		//nolint:gosec,staticcheck // G103, SA1019: test only, as said above.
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
		t.Fatal(err)
	}
	end := bytes.IndexByte(name[:], 0)
	if end < 0 {
		end = len(name)
	}
	return string(name[:end])
}
