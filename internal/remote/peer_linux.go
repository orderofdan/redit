package remote

import (
	"net"
	"os"
	"strconv"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/core"
)

// thisConnection says whether a socket belongs to the SSH connection redit
// runs in: the process listening on it, which SO_PEERCRED names, is one of
// redit's ancestors, the sshd process of this connection
// (docs/research/ssh-socket-forwarding.md). It holds through sudo and su,
// which stay in the process tree, and not inside tmux or screen.
func thisConnection(raw net.Conn) bool {
	pid, ok := peerPID(raw)
	return ok && core.IsAncestor(pid, os.Getppid(), parentOf)
}

// peerPID gives the ID of the process listening on the other end of a Unix
// socket, as it was when it called listen.
func peerPID(raw net.Conn) (int, bool) {
	unixConn, ok := raw.(*net.UnixConn)
	if !ok {
		return 0, false
	}
	sc, err := unixConn.SyscallConn()
	if err != nil {
		return 0, false
	}
	var cred *unix.Ucred
	var credErr error
	err = sc.Control(func(fd uintptr) {
		cred, credErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	})
	if err != nil || credErr != nil || cred.Pid <= 0 {
		return 0, false
	}
	return int(cred.Pid), true
}

// parentOf reads a process's parent ID from /proc, which every user can read.
func parentOf(pid int) (int, bool) {
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, false
	}
	return core.ParentOf(string(stat))
}
