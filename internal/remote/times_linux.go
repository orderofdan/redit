//go:build linux

package remote

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// setModified sets the modification time of the open file f, leaving its
// access time: utimensat with no path acts on the descriptor itself, as
// glibc's futimens does, so a name swapped meanwhile changes nothing (RD-103).
// The x/sys package has no futimens, and its Futimes goes through /proc.
func setModified(f timedFile, t time.Time) error {
	ts := [2]unix.Timespec{{Nsec: unix.UTIME_OMIT}, unix.NsecToTimespec(t.UnixNano())}
	//nolint:gosec // G103: the call's timespec array, as x/sys passes it.
	_, _, errno := unix.Syscall6(
		unix.SYS_UTIMENSAT,
		f.Fd(),
		0,
		uintptr(unsafe.Pointer(&ts[0])),
		0,
		0,
		0,
	)
	runtime.KeepAlive(f) // the descriptor stays open through the call
	if errno != 0 {
		return fmt.Errorf("set the modification time: %w", errno)
	}
	return nil
}
