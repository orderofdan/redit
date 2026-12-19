package local

import (
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// startsDirectly says whether Windows starts the program itself, rather than
// through cmd.exe, which reads characters such as & and % in its arguments as
// commands. Go quotes arguments for ordinary programs only (os/exec, Command),
// and a session file's name comes from the server, so only programs ending in
// .exe or .com are started.
func startsDirectly(program string) bool {
	ext := strings.ToLower(filepath.Ext(startPath(program)))
	return ext == ".exe" || ext == ".com"
}

// startPath is the program as Windows names it: Windows drops trailing dots
// and spaces, which makes a code.cmd with a dot after it code.cmd. Starting
// the name without them also keeps Go from looking the program up again.
func startPath(program string) string {
	return strings.TrimRight(program, ". ")
}

// programName is how messages name a program: its file name without .exe or
// .com, so C:\Tools\editor.exe is "editor".
func programName(program string) string {
	name := filepath.Base(program)
	if ext := strings.ToLower(filepath.Ext(name)); ext == ".exe" || ext == ".com" {
		return name[:len(name)-len(ext)]
	}
	return name
}

// detached starts the editor in a process group of its own, so Ctrl+C in
// redit-local's console does not reach a console editor.
func detached() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}
