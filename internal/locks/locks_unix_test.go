//go:build unix

package locks

import (
	"syscall"
	"testing"
)

// Each flock error means what docs/research/flock-errors.md found.
func TestClassify(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err  error
		want Kind
	}{
		{nil, None},
		{syscall.EWOULDBLOCK, Held},
		{syscall.EACCES, MaybeHeld},
		{syscall.EDEADLK, MaybeHeld},
		{syscall.EINTR, MaybeHeld},
		{syscall.ENOLCK, NoLocks},
		{syscall.ENOTSUP, NoLocks},
		{syscall.EOPNOTSUPP, NoLocks},
		{syscall.ENOSYS, NoLocks},
		{syscall.EIO, Failed},
		{syscall.EBADF, Failed},
		{syscall.ESTALE, Failed},
		{syscall.Errno(524), Failed},
	} {
		if got := Classify(tt.err); got != tt.want {
			t.Errorf("%v: %v, want %v", tt.err, got, tt.want)
		}
	}
}
