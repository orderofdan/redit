package remote

import (
	"os"
	"strconv"

	"github.com/orderofdan/redit/internal/core"
)

// parentArgs gives the command line of the program that started redit, from
// /proc, which every user can read: sudoedit's names the real files behind
// its copies. It gives nil when it cannot be read.
func parentArgs() []string {
	cmdline, err := os.ReadFile("/proc/" + strconv.Itoa(os.Getppid()) + "/cmdline")
	if err != nil {
		return nil
	}
	return core.NULArgs(cmdline)
}
