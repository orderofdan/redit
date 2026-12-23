//go:build linux || darwin || freebsd

package remote

import (
	"net"
	"os"

	"github.com/orderofdan/redit/internal/core"
)

// thisConnection says whether a socket belongs to the SSH connection redit
// runs in: the process listening on it is one of redit's ancestors, the sshd
// process of this connection (docs/research/ssh-socket-forwarding.md). It
// holds through sudo and su, which stay in the process tree, and not inside
// tmux or screen. Each system names that process its own way (peerPIDOf).
func thisConnection(raw net.Conn) bool {
	pid, ok := peerPID(raw)
	return ok && core.IsAncestor(pid, os.Getppid(), parentOf)
}

// peerPID gives the ID of the process listening on the other end of a Unix
// socket.
func peerPID(raw net.Conn) (int, bool) {
	unixConn, ok := raw.(*net.UnixConn)
	if !ok {
		return 0, false
	}
	sc, err := unixConn.SyscallConn()
	if err != nil {
		return 0, false
	}
	var pid int
	var pidErr error
	err = sc.Control(func(fd uintptr) { pid, pidErr = peerPIDOf(int(fd)) })
	if err != nil || pidErr != nil || pid <= 0 {
		return 0, false
	}
	return pid, true
}
