//go:build !linux && !darwin && !freebsd

package remote

import "os"

// removeFile removes a name from the folder r holds, on systems redit does
// not run on, where os.Root's Remove also removes an empty folder; this
// version lets the package build and test elsewhere.
func removeFile(r *os.Root, name string) error {
	return r.Remove(name) //nolint:wrapcheck // the caller names the file.
}
