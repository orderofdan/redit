//go:build !linux && !darwin && !freebsd

package remote

// writable checks nothing outside Linux, where redit does not run; the write
// itself still reports a file it cannot write.
func writable(string) error {
	return nil
}

// mayCreateIn checks nothing outside Linux, as writable.
func mayCreateIn(string) error {
	return nil
}
