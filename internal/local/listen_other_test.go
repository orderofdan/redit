//go:build !windows

package local

import (
	"errors"
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// A port below 1024 needs administrator rights, and the line says to choose
// another.
func TestPortPrivileged(t *testing.T) {
	t.Parallel()
	ln, err := Listen(t.Context(), 1)
	if err == nil {
		_ = ln.Close()
		t.Skip("this system lets any user listen on port 1")
	}
	listenErr, ok := errors.AsType[*ListenError](err)
	if !ok || !portPrivileged(err) {
		t.Fatalf("port 1: %v, want a privileged port", err)
	}
	if got, want := listenErr.Problem("s.toml"), output.PortPrivileged(1, "s.toml"); got != want {
		t.Errorf("problem %q, want %q", got, want)
	}
}
