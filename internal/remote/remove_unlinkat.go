//go:build linux || darwin

package remote

import (
	"io/fs"
	"os"

	"golang.org/x/sys/unix"
)

// removeFile removes a name from the folder r holds, through that folder,
// with unlinkat and no flags, which removes no folder: os.Root's Remove
// tries again with AT_REMOVEDIR, so it would remove an empty folder put at
// the name since redit looked (RD-106). Linux and macOS have no call that
// removes a name only while it leads to the open file, so the file is not
// used here (RD-107).
func removeFile(r *os.Root, name string, _ openFile) error {
	folder, err := r.Open(".")
	if err != nil {
		return err //nolint:wrapcheck // the caller names the file.
	}
	defer folder.Close() //nolint:errcheck // a folder only removed from.
	if err = unix.Unlinkat(int(folder.Fd()), name, 0); err != nil {
		return &fs.PathError{Op: "unlinkat", Path: name, Err: err}
	}
	return nil
}
