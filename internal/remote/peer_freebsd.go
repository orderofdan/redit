package remote

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/core"
)

// peerPIDOf is the listening process that LOCAL_PEERCRED names, as it was
// when it called listen: its xucred's cr_pid, which x/sys leaves unnamed at
// the end of the struct (docs/research/macos-freebsd-servers.md).
func peerPIDOf(fd int) (int, error) {
	cred, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	if err != nil {
		return 0, err //nolint:wrapcheck // read only as no answer.
	}
	if cred.Version != xucredVersion {
		return 0, errXucredVersion
	}
	// The last pointer-sized field, the union that holds cr_pid, read where
	// FreeBSD puts it, inside the struct x/sys allocated.
	//nolint:gosec // G103: reads within the struct, as the research shows.
	pid := *(*int32)(unsafe.Add(unsafe.Pointer(cred), unix.SizeofXucred-unsafe.Sizeof(uintptr(0))))
	return int(pid), nil
}

// xucredVersion is XUCRED_VERSION, the only layout read, which x/sys does not
// define; the struct is 88 bytes on the 64-bit systems redit is built for,
// which the two arrays below check as the program is built.
const xucredVersion = 0

var (
	_ [unix.SizeofXucred - 88]byte
	_ [88 - unix.SizeofXucred]byte
)

// errXucredVersion is an xucred of a layout not read.
var errXucredVersion = errors.New("an xucred of another version")

// parentOf reads a process's parent ID through the kern.proc.pid sysctl.
func parentOf(pid int) (int, bool) {
	kinfo, err := unix.SysctlRaw("kern.proc.pid", pid)
	if err != nil {
		return 0, false
	}
	return core.FreeBSDParent(kinfo)
}
