//go:build !linux && !darwin && !freebsd

package remote

// parentArgs is the command line of the program that started redit, which
// redit reads on Linux, macOS and FreeBSD only.
func parentArgs() []string { return nil }
