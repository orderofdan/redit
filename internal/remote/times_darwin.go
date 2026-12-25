//go:build darwin

package remote

import (
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// errNotTheFile is a name that no longer leads to the open file, whose time
// is then left as it is.
var errNotTheFile = errors.New("the name leads to another file now")

// setModified sets the modification time of the open file f by its name,
// once the name still leads to it: x/sys gives macOS no call that sets a
// time through a descriptor to the nanosecond, and sudoedit and crontab
// compare nanoseconds, so a time set to the microsecond would have them
// install the original over the real file (owner, 2026-12-25, RD-103). In the
// moment between the look and the setting, a program that can rename files
// in the folder could have its own file's time set, which it could do
// itself; SECURITY.md states the gap.
func setModified(f timedFile, t time.Time) error {
	var opened, named unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &opened); err != nil {
		return fmt.Errorf("look at the open file: %w", err)
	}
	if err := unix.Lstat(f.Name(), &named); err != nil {
		return fmt.Errorf("look at %s: %w", f.Name(), err)
	}
	if opened.Dev != named.Dev || opened.Ino != named.Ino {
		return errNotTheFile
	}
	return os.Chtimes(f.Name(), time.Time{}, t) //nolint:wrapcheck // the caller ignores it.
}
