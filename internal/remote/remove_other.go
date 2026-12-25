//go:build !linux && !darwin && !freebsd

package remote

import "os"

// removeFile removes a name from the folder r holds, on systems redit does
// not run on, where os.Root's Remove also removes an empty folder, closing
// the file first, as Windows removes no open file; this version lets the
// package build and test elsewhere.
func removeFile(r *os.Root, name string, f openFile) error {
	_ = f.Close()         // nothing written; the caller closes it again, which changes nothing
	return r.Remove(name) //nolint:wrapcheck // the caller names the file.
}
