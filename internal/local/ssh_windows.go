package local

import (
	"os"
	"os/exec"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// otherSSH are the ssh programs Windows ships beside the one on PATH: its
// own OpenSSH, which PowerShell, cmd and other programs use, while Git Bash
// puts Git's ssh first on PATH; both read the same SSH config.
func otherSSH() []string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		return nil
	}
	return []string{filepath.Join(root, "System32", "OpenSSH", "ssh.exe")}
}

// tieToUs makes ssh, once started, end when redit-local ends, as when it is
// killed itself: Windows ends every process of a job whose last handle
// closes, and the job's handle is redit-local's alone, open until it ends.
// The ssh process joins the job a moment after it starts, before it reads
// its config, let alone starts a ProxyCommand. It is a best effort, so a failure leaves
// ssh as it was.
func tieToUs(*exec.Cmd) func(*os.Process) {
	return func(p *os.Process) {
		job, err := windows.CreateJobObject(nil, nil)
		if err != nil {
			return
		}
		if !killsOnClose(job) || !joinJob(job, p.Pid) {
			_ = windows.CloseHandle(job)
		}
	}
}

// killsOnClose sets the job to end its processes when its last handle
// closes.
func killsOnClose(job windows.Handle) bool {
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	//nolint:gosec // G103: the call takes the structure's address as a number.
	_, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
	return err == nil
}

// joinJob puts the process with the ID into the job.
func joinJob(job windows.Handle, pid int) bool {
	//nolint:gosec // G115: a Windows process ID is a 32-bit number.
	process, err := windows.OpenProcess(
		windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE,
		false,
		uint32(pid),
	)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(process) //nolint:errcheck // the job holds ssh now
	return windows.AssignProcessToJobObject(job, process) == nil
}
