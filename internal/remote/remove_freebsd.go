//go:build freebsd

package remote

import (
	"io/fs"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

// sysFunlinkat is FreeBSD's funlinkat, from FreeBSD 13.0, which x/sys does
// not number (sys/kern/syscalls.master).
const sysFunlinkat = 568

// removeFile removes a name from the folder r holds, through that folder,
// only while the name leads to the file f holds open, with funlinkat, which
// fails with EDEADLK otherwise, so the look and the removal are one step
// (RD-107). Without AT_REMOVEDIR it removes no folder (RD-106).
func removeFile(r *os.Root, name string, f openFile) error {
	folder, err := r.Open(".")
	if err != nil {
		return err //nolint:wrapcheck // the caller names the file.
	}
	defer folder.Close() //nolint:errcheck // a folder only removed from.
	path, err := unix.BytePtrFromString(name)
	if err != nil {
		return &fs.PathError{Op: "funlinkat", Path: name, Err: err}
	}
	//nolint:gosec // G103: the name as the call takes it, as x/sys passes one.
	_, _, errno := unix.Syscall6(
		sysFunlinkat,
		folder.Fd(),
		uintptr(unsafe.Pointer(path)),
		f.Fd(),
		0,
		0,
		0,
	)
	runtime.KeepAlive(path)
	runtime.KeepAlive(f) // the descriptors stay open through the call
	runtime.KeepAlive(folder)
	if errno != 0 {
		return &fs.PathError{Op: "funlinkat", Path: name, Err: errno}
	}
	return nil
}
