package local

import (
	"os"
	"os/exec"
	"syscall"
)

// tieToUs makes ssh end when redit-local ends, as when it is killed itself:
// Linux sends SIGTERM to a child whose parent is gone. The signal follows
// the thread that started ssh, so connect keeps that thread until ssh ends.
func tieToUs(cmd *exec.Cmd) func(*os.Process) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGTERM
	return func(*os.Process) {}
}
