package remote

import "golang.org/x/sys/unix"

// peerPIDOf is the process that LOCAL_PEERPID names: the last that used the
// listening socket, for sshd its process of this connection
// (docs/research/macos-freebsd-servers.md). It answers only while the other
// end is still connected, unlike Linux and FreeBSD, so a socket whose helper
// has already closed the connection gives no answer and is tried as any
// other.
func peerPIDOf(fd int) (int, error) {
	pid, err := unix.GetsockoptInt(fd, unix.SOL_LOCAL, unix.LOCAL_PEERPID)
	if err != nil {
		return 0, err //nolint:wrapcheck // read only as no answer.
	}
	return pid, nil
}

// parentOf reads a process's parent ID through the kern.proc.pid sysctl.
func parentOf(pid int) (int, bool) {
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return 0, false
	}
	return int(info.Eproc.Ppid), info.Eproc.Ppid >= 0
}
