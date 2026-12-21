//go:build !windows

package local

// otherSSH are the ssh programs the system ships beside the one on PATH,
// such as Homebrew's: /usr/bin/ssh, which programs that do not read PATH
// use, and which reads the same SSH config.
func otherSSH() []string {
	return []string{"/usr/bin/ssh"}
}
