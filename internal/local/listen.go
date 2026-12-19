package local

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"github.com/orderofdan/redit/internal/output"
)

// Listen listens on the port on 127.0.0.1 only, so no other computer can
// reach the helper; SSH forwards redit's socket to it.
func Listen(ctx context.Context, port int) (net.Listener, error) {
	var config net.ListenConfig
	ln, err := config.Listen(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return nil, &ListenError{Port: port, Err: err}
	}
	return ln, nil
}

// A ListenError is a port the helper could not listen on.
type ListenError struct {
	Port int
	Err  error
}

func (e *ListenError) Error() string { return fmt.Sprintf("listen on port %d: %v", e.Port, e.Err) }

func (e *ListenError) Unwrap() error { return e.Err }

// Problem is the line redit-local prints for a port it could not listen on:
// taken by another program, or reserved by Windows for Hyper-V or WSL.
func (e *ListenError) Problem(settingsFile string) string {
	switch {
	case portInUse(e.Err):
		return output.PortInUse(e.Port, settingsFile)
	case portReserved(e.Err):
		return output.PortReserved(e.Port, settingsFile)
	case portPrivileged(e.Err):
		return output.PortPrivileged(e.Port, settingsFile)
	default:
		return output.ListenFailed(e.Port, e.Err)
	}
}
