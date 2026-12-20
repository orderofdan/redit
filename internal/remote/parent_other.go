//go:build !linux

package remote

// parentArgs is the command line of the program that started redit, which
// redit reads on Linux only.
func parentArgs() []string { return nil }
