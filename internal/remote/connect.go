package remote

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

// How long redit waits for a socket to accept, and by default for the
// handshake. A socket whose helper is not running accepts, then says nothing
// or closes.
const (
	dialTimeout      = 2 * time.Second
	handshakeTimeout = 5 * time.Second
)

// ErrNoHelper is no socket leading to a helper that answered.
var ErrNoHelper = errors.New("no redit-local answered")

// A socket is a forwarded socket and the key of the computer it leads to.
type socket struct {
	path, key string
}

// sockets lists the forwarded sockets, redit-NAME.sock, in the order of the
// places' folders, each with the key of the same name (decision 0008).
func sockets(places Places) []socket {
	var found []socket
	for _, dir := range places.SocketDirs {
		entries, _ := os.ReadDir(dir) // a folder that is missing or unreadable holds no sockets
		for _, entry := range entries {
			if name, ok := core.SocketName(entry.Name()); ok {
				found = append(found, socket{
					path: filepath.Join(dir, entry.Name()),
					key:  filepath.Join(places.Keys, name+".key"),
				})
			}
		}
	}
	return found
}

// Connect finds a socket whose helper passes the handshake, trying each in
// turn and giving each socket the time handshake allows to pass it. A socket's key is read only once the socket accepts, so a stale
// socket from another computer is not mistaken for a missing key. When none
// passes, it returns the most telling reason: a handshake that failed (a
// wrong key, another version), then a key that cannot be used, then
// ErrNoHelper.
func Connect(
	ctx context.Context,
	places Places,
	handshake time.Duration,
) (*proto.Conn, net.Conn, error) {
	var handshakeErr, keyErr error
	for _, s := range sockets(places) {
		conn, raw, err := dial(ctx, s, handshake)
		var key *KeyError
		switch {
		case err == nil:
			return conn, raw, nil
		case errors.As(err, &key):
			keyErr = first(keyErr, err)
		case !isSilent(err):
			handshakeErr = first(handshakeErr, err)
		}
	}
	return nil, nil, first(handshakeErr, first(keyErr, ErrNoHelper))
}

// first keeps the first error.
func first(kept, next error) error {
	if kept != nil {
		return kept
	}
	return next
}

// dial connects to one socket, reads its key, and runs the handshake within
// the time given.
func dial(
	ctx context.Context,
	s socket,
	handshake time.Duration,
) (*proto.Conn, net.Conn, error) {
	dialer := net.Dialer{Timeout: dialTimeout}
	raw, err := dialer.DialContext(ctx, "unix", s.path)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to %s: %w", s.path, err)
	}
	// A signal ends the handshake at once rather than at its deadline.
	stopHandshake := context.AfterFunc(ctx, func() { _ = raw.SetDeadline(time.Now()) })
	defer stopHandshake()
	key, err := readKey(s.key)
	if err == nil {
		err = raw.SetDeadline(time.Now().Add(handshake))
	}
	var conn *proto.Conn
	if err == nil {
		conn, err = proto.HandshakeRedit(raw, key, rand.Reader)
	}
	if err == nil {
		err = raw.SetDeadline(time.Time{})
	}
	if err != nil {
		_ = raw.Close()
		return nil, nil, err //nolint:wrapcheck // the key's and proto's errors are read as they are.
	}
	return conn, raw, nil
}

// isSilent says whether a socket led nowhere: it refused or was gone, closed,
// reset or said nothing in time. A socket whose helper is not running accepts
// and then closes with redit's hello unread, which Linux reports as a reset.
func isSilent(err error) bool {
	var netErr net.Error
	var opErr *net.OpError
	return connectionLost(err) || errors.As(err, &netErr) && netErr.Timeout() ||
		errors.As(err, &opErr) && opErr.Op == "dial"
}
