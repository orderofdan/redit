package remote

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
)

// peerPID finds the process that listens on a socket, here the test itself,
// and parentOf reads this process's parent from /proc.
func TestPeerPID(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	serveSocket(t, dir, "me", func(net.Conn) {})
	var d net.Dialer
	c, err := d.DialContext(t.Context(), "unix", filepath.Join(dir, core.SocketFile("me")))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if pid, ok := peerPID(c); !ok || pid != os.Getpid() {
		t.Errorf("peer %d, %v; want this process, %d", pid, ok, os.Getpid())
	}
	if parent, ok := parentOf(os.Getpid()); !ok || parent != os.Getppid() {
		t.Errorf("parent %d, %v; want %d", parent, ok, os.Getppid())
	}
	if thisConnection(c) {
		t.Error("a socket this process listens on is taken as an ancestor's")
	}
}

// parentArgs reads the command line of the process that started this one,
// here go test or the shell, split into arguments without NUL bytes.
func TestParentArgs(t *testing.T) {
	t.Parallel()
	args := parentArgs()
	if len(args) == 0 || args[0] == "" {
		t.Fatalf("parent's arguments %q", args)
	}
	for _, arg := range args {
		if strings.ContainsRune(arg, 0) {
			t.Errorf("an argument holds a NUL byte: %q", arg)
		}
	}
}
