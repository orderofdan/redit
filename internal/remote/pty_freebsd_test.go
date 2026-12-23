package remote

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

// openMaster opens a pseudo-terminal's master with FreeBSD's posix_openpt
// system call, whose slave needs no grant or unlock (RD-54). The master is
// non-blocking, so closing it ends a read that waits on it, as with the other
// systems' /dev/ptmx, and closed on exec, as os.OpenFile's files are.
func openMaster(t *testing.T) *os.File {
	t.Helper()
	fd, _, errno := unix.Syscall(
		unix.SYS_POSIX_OPENPT,
		unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC,
		0,
		0,
	)
	if errno != 0 {
		t.Skipf("no pseudo-terminals: %v", errno)
	}
	if err := unix.SetNonblock(int(fd), true); err != nil {
		_ = unix.Close(int(fd))
		t.Fatal(err)
	}
	master := os.NewFile(fd, "ptmx")
	t.Cleanup(func() { _ = master.Close() })
	return master
}
