package local

import "golang.org/x/sys/windows"

// tiesSSH says this system ends ssh with redit-local (tieToUs).
const tiesSSH = true

// processAlive says whether the process runs.
func processAlive(pid int) bool {
	//nolint:gosec // G115: a Windows process ID is a 32-bit number.
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h) //nolint:errcheck // a test's handle.
	event, _ := windows.WaitForSingleObject(h, 0)
	return event == uint32(windows.WAIT_TIMEOUT)
}

// killProcess ends the process, after a test found it still running.
func killProcess(pid int) {
	//nolint:gosec // G115: as above.
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(pid))
	if err == nil {
		_ = windows.TerminateProcess(h, 1)
		_ = windows.CloseHandle(h)
	}
}
