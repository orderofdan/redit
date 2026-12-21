package local

import (
	"os"
	"path/filepath"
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
