package local

import "golang.org/x/sys/windows"

// acceptPassing are the Accept errors that pass (passing), as Winsock words
// them: running out of socket handles or buffer space. A connection gone
// before it was taken, WSAECONNRESET, Go's Accept already retries.
var acceptPassing = []error{windows.WSAEMFILE, windows.WSAENOBUFS}
