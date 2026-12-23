package remote

import (
	"os"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/core"
)

// parentArgs gives the command line of the program that started redit,
// through the kern.proc.args sysctl, which every user may read by default:
// sudoedit's names the real files behind its copies.
func parentArgs() []string {
	raw, err := unix.SysctlRaw("kern.proc.args", os.Getppid())
	if err != nil {
		return nil
	}
	return core.NULArgs(raw)
}
