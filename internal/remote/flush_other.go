//go:build !linux && !darwin && !freebsd

package remote

// discardInput does nothing on systems redit does not run on; this
// version lets the package build and test elsewhere.
func discardInput(int) {}
