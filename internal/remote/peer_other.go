//go:build !linux

package remote

import "net"

// thisConnection is the ancestor check, which redit has on Linux only:
// elsewhere no socket is known to be this connection's.
func thisConnection(net.Conn) bool { return false }
