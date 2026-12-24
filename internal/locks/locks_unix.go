//go:build unix

package locks

import (
	"errors"
	"syscall"
)

// A Kind is what an error from flock means.
type Kind int

// The kinds of flock errors.
const (
	None      Kind = iota // no error: the lock is taken
	Held                  // another process holds it
	MaybeHeld             // held as far as can be told: SMB's EACCES or FreeBSD's EDEADLK, or a signal ended the wait
	NoLocks               // the file system takes no locks: ENOLCK, ENOTSUP, EOPNOTSUPP or ENOSYS
	Failed                // a real failure, such as EIO
)

// Classify says what a flock error means.
func Classify(err error) Kind {
	switch {
	case err == nil:
		return None
	case errors.Is(err, syscall.EWOULDBLOCK):
		return Held
	case errors.Is(err, syscall.EACCES),
		errors.Is(err, syscall.EDEADLK),
		errors.Is(err, syscall.EINTR):
		return MaybeHeld
	case errors.Is(err, errors.ErrUnsupported), errors.Is(err, syscall.ENOLCK):
		return NoLocks
	}
	return Failed
}
