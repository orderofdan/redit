//go:build unix

package local

import "syscall"

// acceptPassing are the Accept errors that pass (passing): running out of
// file handles, for the process or the system, or of memory for a socket.
// A connection gone before it was taken, ECONNABORTED, Go's Accept already
// retries.
var acceptPassing = []error{syscall.EMFILE, syscall.ENFILE, syscall.ENOBUFS, syscall.ENOMEM}
