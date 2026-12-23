//go:build linux || darwin || freebsd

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
// and parentOf reads this process's parent, each the way its system gives
// them (RD-52).
func TestPeerPID(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	serveSocket(
		t,
		dir,
		"me",
		func(net.Conn) { <-t.Context().Done() },
	) // macOS answers only while connected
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

// serveSocket listens on dir/redit-NAME.sock and serves each connection in
// turn, until the test ends: redit connects twice to a computer chosen from
// several, once to find it and once to use it.
func serveSocket(t *testing.T, dir, name string, serve func(net.Conn)) {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "unix", filepath.Join(dir, core.SocketFile(name)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			serve(c)
			_ = c.Close()
		}
	}()
}
