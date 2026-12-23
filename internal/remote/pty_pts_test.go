//go:build linux || freebsd

package remote

import (
	"fmt"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

// slaveName names a pseudo-terminal's slave by its number, as ptsname does
// on Linux and FreeBSD.
func slaveName(t *testing.T, master *os.File) string {
	t.Helper()
	var n int
	err := withFD(master, func(fd int) error {
		var numberErr error
		n, numberErr = unix.IoctlGetInt(fd, unix.TIOCGPTN)
		return numberErr
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("/dev/pts/%d", n)
}
