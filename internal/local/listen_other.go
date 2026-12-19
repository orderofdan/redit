//go:build !windows

package local

import (
	"errors"
	"syscall"
)

// portInUse says another program listens on the port.
func portInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE)
}

// portReserved is false outside Windows, which alone reserves ranges of ports.
func portReserved(error) bool {
	return false
}

// portPrivileged says the system keeps the port for administrators, as Linux
// does below net.ipv4.ip_unprivileged_port_start, 1024 by default (seen in WSL
// by TestPortPrivileged; a system that allows it skips that test).
func portPrivileged(err error) bool {
	return errors.Is(err, syscall.EACCES)
}
