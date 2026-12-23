package remote

import (
	"os"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/core"
)

// parentArgs gives the command line of the program that started redit,
// through the kern.procargs2 sysctl, which macOS gives only for a process of
// the same user: under sudoedit, whose sudo runs as root, it gives nil, and
// the copies keep sudoedit's names (docs/research/macos-freebsd-servers.md).
func parentArgs() []string {
	raw, err := unix.SysctlRaw("kern.procargs2", os.Getppid())
	if err != nil {
		return nil
	}
	return core.ProcArgs2(raw)
}
