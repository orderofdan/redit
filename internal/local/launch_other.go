//go:build !windows

package local

import (
	"path/filepath"
	"syscall"
)

// startsDirectly is true outside Windows, where a program gets its arguments
// as they are, without a command interpreter between.
func startsDirectly(string) bool {
	return true
}

// startPath is the program as found: outside Windows, a name means itself.
func startPath(program string) string {
	return program
}

// programName is how messages name a program: its file name, whole, since a
// dot in it, as in org.gnome.TextEditor, is part of the name.
func programName(program string) string {
	return filepath.Base(program)
}

// detached starts the editor in a session of its own, so Ctrl+C in
// redit-local's terminal, or closing that terminal, does not reach the editor
// and lose the user's unsaved text.
func detached() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
