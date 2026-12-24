package remote

import (
	"context"
	"crypto/rand"
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/orderofdan/redit/internal/idle"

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
// handshake, with the socket under it, when one passed, the computer it runs
// on, and whether that socket is proven to be this SSH connection's or the
// one the user chose; or the computers to choose from; and what it found on
// the way.
type Connection struct {
	Conn     *proto.Conn
	Raw      *idle.Conn
	Computer string
	Proven   bool
	Choices  []Choice
	Found    Found
}

// A Choice is a computer whose helper passed the handshake, for the user to
// choose, with the socket that leads to it.
type Choice struct {
	Computer string
	socket   socket
}

// ConnectOptions are how Connect finds the helper: the time a socket has to
// pass the handshake; Mine, which says whether a socket belongs to this SSH
// connection; and AskForOne, which makes a single helper that is not proven
// to be this connection's a choice too, so the user is asked even then.
type ConnectOptions struct {
	Handshake time.Duration
	Mine      func(net.Conn) bool
	AskForOne bool
}

// Found is what Connect found on the way, whatever it returns: the stale
// redit-NAME.sock sockets it removed (a stale socket for one connection is
// removed without being listed), the stale sockets it could not remove, and
// whether any socket accepted a connection, which a live sshd's socket does
// even when no helper answers.
type Found struct {
	Removed    []string
	NotRemoved []NotRemoved
	Reached    bool
}

// NotRemoved is a stale socket that could not be removed, and why, and
// whether it was made for one connection, which never stops a later
// forward.
type NotRemoved struct {
	Path          string
	Err           error
	OneConnection bool
}

// A socket is a forwarded socket, the name of the computer it leads to, that
// computer's key, and the ID of the user both belong to. A socket for one
// connection, which redit-local ssh makes (oneConnection), is left behind by every
// connection that ends, so a dead one is removed without a word.
type socket struct {
	path, name, key string
	owner           int
	oneConnection   bool
}

// sockets lists the forwarded sockets, redit-NAME.sock and
// redit-NAME.ID.sock, in the order of the places' folders, each with the key
// of the computer's name (decision 0008).
func sockets(places Places) []socket {
	var found []socket
	for _, dir := range places.SocketDirs {
		entries, _ := os.ReadDir(dir) // a folder that is missing or unreadable holds no sockets
		for _, entry := range entries {
			if name, oneConnection, ok := core.SocketName(entry.Name()); ok {
				found = append(found, socket{
					path:          filepath.Join(dir, entry.Name()),
					name:          name,
					key:           filepath.Join(places.Keys, core.KeyFileName(name)),
					owner:         places.Owner,
					oneConnection: oneConnection,
				})
			}
		}
	}
	return found
}

// Connect finds the helper to use. It connects to every socket first. A
// socket that refuses has nothing listening: an earlier SSH connection left it
// behind, which released sshd versions do, and it stops the next connection's
// forward, so it is removed (removeStale). Of the sockets that accept, the
// ones Mine says belong to this SSH connection are the only ones tried when
// there are any, so files never open on another computer than the one the
// user types at; otherwise, as inside tmux, every one is tried. A socket's key
// is read only oneConnection it accepts, so a stale socket from another computer is not
// mistaken for a missing key. The handshakes run at the same time, each
// within the Handshake time, so a silent socket, such as a sleeping laptop's,
// delays no other, nor uses up another helper's time to be greeted. When one
// passes, that is the helper; when several do, or one that is not proven and
// AskForOne is set, their computers are the Choices, and ConnectTo connects
// to the one chosen. When none passes, it returns the most telling reason: a
// handshake that failed (a wrong key, another version), then a key that
// cannot be used, then ErrNoHelper. What it found comes back either way.
func Connect(ctx context.Context, places Places, o ConnectOptions) (Connection, error) {
	return connect(ctx, sockets(places), o)
}

// ConnectTo connects to the helper of the computer the user chose. It counts
// as proven: the user said it is the computer they are at.
func ConnectTo(ctx context.Context, chosen Choice, handshake time.Duration) (Connection, error) {
	return connect(ctx, []socket{chosen.socket}, ConnectOptions{
		Handshake: handshake,
		Mine:      func(net.Conn) bool { return true },
	})
}

// connect is Connect for the sockets given.
func connect(ctx context.Context, candidates []socket, o ConnectOptions) (Connection, error) {
	var found Found
	live, proven := onlyOurs(found.reach(ctx, candidates), o.Mine)
	conns, results := shakeAll(ctx, live, o.Handshake)
	var passed []Choice
	var c Connection
	var handshakeErr, keyErr error
	for i, err := range results {
		var key *KeyError
		switch {
		case err == nil && slices.ContainsFunc(passed, func(p Choice) bool { return p.Computer == live[i].name }):
			// Another socket of the same computer passed: its name picks its
			// key, so it is the same helper, and the user is not asked to
			// choose between two of one name.
			_ = live[i].raw.Close()
		case err == nil:
			passed = append(passed, Choice{Computer: live[i].name, socket: live[i].socket})
			c = Connection{Conn: conns[i], Raw: live[i].raw, Computer: live[i].name, Proven: proven}
		case errors.As(err, &key):
			keyErr = first(keyErr, err)
		case !isSilent(err):
			handshakeErr = first(handshakeErr, err)
		}
	}
	switch {
	case len(passed) == 0:
		return Connection{Found: found}, first(handshakeErr, first(keyErr, ErrNoHelper))
	case len(passed) == 1 && (proven || !o.AskForOne):
		c.Found = found
		return c, nil
	default:
		for i, err := range results {
			if err == nil {
				_ = live[i].raw.Close() // the chosen one is connected to again; a closed one stays closed
			}
		}
		return Connection{Choices: passed, Found: found}, nil
	}
}

// shakeAll runs the handshake with each socket at the same time, and gives
// each socket's connection or error in the sockets' order.
func shakeAll(
	ctx context.Context,
	live []reached,
	handshake time.Duration,
) ([]*proto.Conn, []error) {
	conns := make([]*proto.Conn, len(live))
	errs := make([]error, len(live))
	var wg sync.WaitGroup
	for i, r := range live {
		wg.Go(func() { conns[i], errs[i] = shake(ctx, r, handshake) })
	}
	wg.Wait()
	return conns, errs
}

// onlyOurs keeps, of the sockets that accepted, those mine says belong to
// this SSH connection, closing the others, and says so, when there are any;
// otherwise all.
func onlyOurs(live []reached, mine func(net.Conn) bool) ([]reached, bool) {
	ours := slices.DeleteFunc(slices.Clone(live), func(r reached) bool { return !mine(r.raw.Conn) })
	if len(ours) == 0 {
		return live, false
	}
	for _, r := range live {
		if !slices.Contains(ours, r) {
			_ = r.raw.Close() // another connection's socket, which is not tried
		}
	}
	return ours, true
}

// reached is a socket that accepted a connection, and that connection.
type reached struct {
	socket
	raw *idle.Conn
}

// reach connects to each socket, within dialTimeout each, removing the stale
// ones, and gives those that accepted. A socket whose sshd still listens
// accepts even when its helper is not running.
func (f *Found) reach(ctx context.Context, candidates []socket) []reached {
	var live []reached
	for _, s := range candidates {
		before, statErr := os.Lstat(s.path)
		// Only a socket of the owner's is connected to, as sshd makes it:
		// under sudo, a link or another file the user put in their folder
		// would make root connect where the user could not.
		if statErr != nil || before.Mode().Type() != fs.ModeSocket || !ownedBy(before, s.owner) {
			continue
		}
		dialer := net.Dialer{Timeout: dialTimeout}
		raw, err := dialer.DialContext(ctx, "unix", s.path)
		switch {
		case err == nil:
			f.Reached = true
			live = append(live, reached{socket: s, raw: idle.New(raw)})
		case errors.Is(err, syscall.ECONNREFUSED):
			f.removeStale(s, before)
		}
	}
	return live
}

// removeStale removes a socket that refused a connection, a socket of the
// places' owner (reach), when it is still the file it was before: sshd with
// StreamLocalBindUnlink may have replaced it with a live one meanwhile, and
// the window left for that is a few system calls wide. Only the sockets'
// files listed in redit's own folders come here (sockets), and only sockets:
// Lstat sees a link as a link, so a link to a socket elsewhere is not one. A
// socket for one connection is not listed as removed, so nothing is said of
// it; one that cannot be removed is.
func (f *Found) removeStale(s socket, before os.FileInfo) {
	path := s.path
	if now, err := os.Lstat(path); err != nil || !os.SameFile(before, now) {
		return
	}
	if err := os.Remove(path); err != nil {
		f.NotRemoved = append(
			f.NotRemoved,
			NotRemoved{Path: path, Err: err, OneConnection: s.oneConnection},
		)
		return
	}
	if !s.oneConnection {
		f.Removed = append(f.Removed, path)
	}
}

// first keeps the first error.
func first(kept, next error) error {
	if kept != nil {
		return kept
	}
	return next
}

// shake reads the key of a socket that accepted and runs the handshake
// within the time given, closing the connection when it fails.
func shake(ctx context.Context, r reached, handshake time.Duration) (*proto.Conn, error) {
	key, err := readKey(r.key, r.owner)
	if err == nil {
		err = r.raw.Within(handshake) // small messages: one deadline for all
	}
	var conn *proto.Conn
	if err == nil {
		// A signal ends the handshake at once rather than at its deadline. One
		// that came before runs Stop at once, in its own goroutine; one that
		// comes after the handshake succeeded is left to Edit's own check.
		stopHandshake := context.AfterFunc(ctx, r.raw.Stop)
		conn, err = proto.HandshakeRedit(r.raw, key, rand.Reader)
		stopHandshake()
	}
	if err == nil {
		err = r.raw.Wait(0)
	}
	if err != nil {
		_ = r.raw.Close()
		return nil, err
	}
	return conn, nil
}

// isSilent says whether a socket led nowhere: it refused or was gone, closed,
// reset or said nothing in time. A socket whose helper is not running accepts
// and then closes with redit's hello unread, which Linux reports as a reset,
// and macOS, when the close comes first, as not connected (RD-66).
func isSilent(err error) bool {
	var netErr net.Error
	return connectionLost(err) || errors.As(err, &netErr) && netErr.Timeout()
}
