//go:build freebsd

package remote

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// setModified sets the modification time of the open file f, leaving its
// access time, with futimens, which x/sys does not wrap (RD-103).
func setModified(f timedFile, t time.Time) error {
	ts := [2]unix.Timespec{{Nsec: unix.UTIME_OMIT}, unix.NsecToTimespec(t.UnixNano())}
	//nolint:gosec // G103: the call's timespec array, as x/sys passes it.
	_, _, errno := unix.Syscall(unix.SYS_FUTIMENS, f.Fd(), uintptr(unsafe.Pointer(&ts[0])), 0)
	runtime.KeepAlive(f) // the descriptor stays open through the call
	if errno != 0 {
		return fmt.Errorf("set the modification time: %w", errno)
	}
	return nil
}
