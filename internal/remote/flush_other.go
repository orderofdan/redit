//go:build !linux

package remote

// discardInput does nothing outside Linux, where redit does not run; this
// version lets the package build and test elsewhere.
func discardInput(int) {}
