package remote

import (
	"os"
	"strconv"
	"strings"
)

// parentArgs gives the command line of the program that started redit, from
// /proc, which every user can read: sudoedit's names the real files behind
// its copies. It gives nil when it cannot be read.
func parentArgs() []string {
	cmdline, err := os.ReadFile("/proc/" + strconv.Itoa(os.Getppid()) + "/cmdline")
	if err != nil || len(cmdline) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(cmdline), "\x00"), "\x00")
}
