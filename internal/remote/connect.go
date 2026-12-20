package remote

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"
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

// A Connection is what Connect gives: the helper's connection after the
// handshake, with the socket under it, when one passed, and what it found on
// the way either way.
type Connection struct {
	Conn  *proto.Conn
	Raw   net.Conn
	Found Found
}

// Found is what Connect found on the way, whatever it returns: the stale
// sockets it removed and those it could not, and whether any socket accepted
// a connection, which a live sshd's socket does even when no helper answers.
type Found struct {
	Removed    []string
	NotRemoved []NotRemoved
	Reached    bool
}

// NotRemoved is a stale socket that could not be removed, and why.
type NotRemoved struct {
	Path string
	Err  error
}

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
// turn and giving each socket the time handshake allows to pass it. A
// socket's key is read only once the socket accepts, so a stale socket from
// another computer is not mistaken for a missing key. A socket that refuses
// the connection has nothing listening: an earlier SSH connection left it
// behind, which released sshd versions do, and it stops the next
// connection's forward, so it is removed (removeStale). When none passes, it
// returns the most telling reason: a handshake that failed (a wrong key,
// another version), then a key that cannot be used, then ErrNoHelper. What it
// found comes back either way.
func Connect(ctx context.Context, places Places, handshake time.Duration) (Connection, error) {
	var handshakeErr, keyErr error
	var found Found
	for _, s := range sockets(places) {
		before, statErr := os.Lstat(s.path)
		conn, raw, err := dial(ctx, s, handshake)
		var key *KeyError
		switch {
		case err == nil:
			return Connection{Conn: conn, Raw: raw, Found: found}, nil
		case errors.Is(err, syscall.ECONNREFUSED) && statErr == nil:
			found.removeStale(s.path, before)
			continue
		case errors.As(err, &key):
			keyErr = first(keyErr, err)
		case !isSilent(err):
			handshakeErr = first(handshakeErr, err)
		}
		found.Reached = found.Reached || !neverReached(err)
	}
	return Connection{Found: found}, first(handshakeErr, first(keyErr, ErrNoHelper))
}

// neverReached says whether a dial found no listener: the socket was gone,
// refused or did not accept in time.
func neverReached(err error) bool {
	var opErr *net.OpError
	return errors.As(err, &opErr) && opErr.Op == "dial"
}

// removeStale removes a socket that refused a connection, when it is a socket
// of the user's and still the file it was before: sshd with
// StreamLocalBindUnlink may have replaced it with a live one meanwhile, and
// the window left for that is a few system calls wide. Only redit-NAME.sock
// files listed in redit's own folders come here (sockets), and Lstat sees a
// link as a link, so a link to a socket elsewhere is not a socket. A file that
// is not a socket refuses too, and is left alone.
func (f *Found) removeStale(path string, before os.FileInfo) {
	if before.Mode().Type() != fs.ModeSocket || !ownedByMe(before) {
		return
	}
	if now, err := os.Lstat(path); err != nil || !os.SameFile(before, now) {
		return
	}
	if err := os.Remove(path); err != nil {
		f.NotRemoved = append(f.NotRemoved, NotRemoved{Path: path, Err: err})
		return
	}
	f.Removed = append(f.Removed, path)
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
	return connectionLost(err) || errors.As(err, &netErr) && netErr.Timeout() || neverReached(err)
}
