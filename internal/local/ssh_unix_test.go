//go:build !windows

package local

import "syscall"

// processAlive says whether the process runs.
func processAlive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// killProcess ends the process, after a test found it still running.
func killProcess(pid int) {
	_ = syscall.Kill(pid, syscall.SIGKILL)
}
