package local

import (
	"errors"
	"net"
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// A port Windows reserves shows as access denied when the helper binds it.
func TestPortReserved(t *testing.T) {
	t.Parallel()
	err := &ListenError{
		Port: 50000,
		Err:  &net.OpError{Op: "listen", Err: os.NewSyscallError("bind", windows.WSAEACCES)},
	}
	if !portReserved(err) || portInUse(err) || portReserved(errors.New("other")) {
		t.Error("the reserved port is not told apart")
	}
}
