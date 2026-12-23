package remote

import (
	"os"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// getTermios is the request that reads a terminal's settings.
const getTermios = unix.TCGETS

// openMaster opens a pseudo-terminal's master through /dev/ptmx and unlocks
// its slave.
func openMaster(t *testing.T) *os.File {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pseudo-terminals: %v", err)
	}
	t.Cleanup(func() { _ = master.Close() })
	if err := withFD(
		master,
		func(fd int) error { return unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0) },
	); err != nil {
		t.Fatal(err)
	}
	return master
}
