package local

import (
	"errors"

	"golang.org/x/sys/windows"
)

// portInUse says another program listens on the port.
func portInUse(err error) bool {
	return errors.Is(err, windows.WSAEADDRINUSE)
}

// portReserved says Windows keeps the port in an excluded range, as it does
// for Hyper-V and WSL, which shows as access denied (docs/DESIGN.md).
func portReserved(err error) bool {
	return errors.Is(err, windows.WSAEACCES)
}

// portPrivileged is false on Windows, where any user can listen on any port
// that is not reserved.
func portPrivileged(error) bool {
	return false
}
