package local

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// How long redit-local waits for redit-local run on this computer: to accept
// and to pass the handshake, as doctor and stop connect.
const (
	localDialTimeout      = 2 * time.Second
	localHandshakeTimeout = 5 * time.Second
)

// How long redit-local stop waits for redit-local run to answer, and then to
// end once it said it stops.
const (
	stopReplyTimeout = 5 * time.Second
	stopEndTimeout   = 15 * time.Second
)

// A helperConn is a connection to redit-local run on this computer that
// passed the handshake as redit's would.
type helperConn struct {
	raw  net.Conn
	conn *proto.Conn
	stop func() bool
}

// connectHelper connects to redit-local run on the port and passes the
// handshake. The connection's raw is nil when nothing answered; its waits end
// when ctx ends.
func connectHelper(ctx context.Context, port int, key []byte) (helperConn, error) {
	raw, err := dialHelper(ctx, port)
	if err != nil {
		return helperConn{}, err
	}
	c := helperConn{raw: raw}
	c.stop = context.AfterFunc(ctx, func() { _ = raw.SetDeadline(time.Now()) })
	_ = raw.SetDeadline(time.Now().Add(localHandshakeTimeout))
	c.conn, err = proto.HandshakeRedit(raw, key, rand.Reader)
	return c, err
}

// Close ends the connection.
func (c helperConn) Close() {
	c.stop()
	_ = c.raw.Close() // nothing more is sent or awaited
}

// A stopper is redit-local stop: it asks the redit-local run that answers on
// the port to stop, with the secret from its stop file; the helper's own stop
// setting says what happens to open files.
type stopper struct {
	port         int
	settingsFile string
	key          []byte
	noKey        error // this computer has no key yet, so nothing it started can be running
	stopFile     string
	filePort     int    // the port the stop file names, read before connecting
	sessions     string // the sessions folder, where the copies of open files stay
	out, errs    io.Writer
	endTimeout   time.Duration // how long to wait for the end; tests shorten it
}

// RunStop is redit-local stop.
func RunStop(ctx context.Context, out, errs io.Writer) int {
	f, err := localFiles()
	s := stopper{
		settingsFile: f.settings,
		out:          out,
		errs:         errs,
		endTimeout:   stopEndTimeout,
	}
	var settings Settings
	if err == nil {
		settings, err = loadForChoice(f.settings, noSystemEditor) // stop needs no editor
		s.port = settings.Port
	}
	if err == nil {
		// Whether others can read the key does not matter here: the stop
		// file proves this computer (decision 0010), and a helper that runs
		// must stay stoppable.
		var readErr error
		s.key, _, readErr = readKey(f.key)
		switch {
		case errors.Is(readErr, fs.ErrNotExist):
			s.noKey = &KeyError{
				File: f.key,
				Err:  readErr,
			} // a problem only when something answers; run checks
		case readErr != nil:
			err = &KeyError{File: f.key, Err: readErr}
		}
	}
	if err == nil {
		s.sessions, err = SessionsRoot()
	}
	if err == nil {
		s.stopFile, err = StopFile()
	}
	if err != nil {
		_ = output.Say(errs, startProblem(err, f.settings)) // nowhere else to report it
		return exitFailed
	}
	return s.run(ctx)
}

// run connects, asks, and says how it went. Without a key, nothing answering
// on the port is the usual Not running, and something answering is the
// missing key (RD-48).
func (s *stopper) run(ctx context.Context) int {
	// Only the port here: the secret is read once the handshake passed, in ask.
	_, s.filePort, _ = readStopFile(s.stopFile)
	if s.noKey != nil {
		switch {
		case s.gone(ctx):
			return sayDone(s.out, output.StopNotRunning(s.port))
		case ctx.Err() != nil:
			return exitFailed
		}
		return sayProblem(s.errs, startProblem(s.noKey, s.settingsFile))
	}
	if s.filePort != 0 && s.filePort != s.port && helperAnswers(ctx, s.filePort, s.key) {
		s.port = s.filePort // the running helper's, from before the port setting changed (RD-65.6)
	}
	c, err := connectHelper(ctx, s.port, s.key)
	if c.raw == nil {
		if ctx.Err() != nil {
			return exitFailed
		}
		return sayDone(s.out, output.StopNotRunning(s.port))
	}
	defer c.Close()
	_, isVersion := errors.AsType[*proto.VersionError](err)
	switch {
	case ctx.Err() != nil:
		return exitFailed
	case err == nil:
		return s.ask(ctx, c)
	case errors.Is(err, proto.ErrWrongKey):
		return sayProblem(s.errs, output.StopWrongKey(s.port, stopHint))
	case isVersion:
		return sayProblem(s.errs, output.StopOther(s.port, stopHint))
	case s.gone(ctx):
		return sayDone(
			s.out,
			output.StopDone(nil, s.sessions),
		) // it stopped meanwhile, as at another stop
	default:
		return sayProblem(s.errs, output.PortInUse(s.port, s.settingsFile))
	}
}

// gone says whether nothing answers on the port: with no key, so nothing
// this computer started can be running; or after a helper closed a stop's
// connection without an answer, when it stopped meanwhile, as when two stops
// come at once or Ctrl+C stopped it, rather than being another program.
func (s stopper) gone(ctx context.Context) bool {
	raw, err := dialHelper(ctx, s.port)
	if err == nil {
		_ = raw.Close() // only a check
	}
	return err != nil && ctx.Err() == nil
}

// dialHelper connects to the port on 127.0.0.1, where redit-local run listens.
func dialHelper(ctx context.Context, port int) (net.Conn, error) {
	dialer := net.Dialer{Timeout: localDialTimeout}
	//nolint:wrapcheck // the callers read it as nothing answering.
	return dialer.DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
}

// helperAnswers says whether this computer's redit-local run answers on the
// port: it passes the handshake with the key.
func helperAnswers(ctx context.Context, port int, key []byte) bool {
	c, err := connectHelper(ctx, port, key)
	if c.raw != nil {
		c.Close()
	}
	return err == nil
}

// ask sends the stop with the secret and says the answer: busy, or stopping,
// after which it waits for the end unless redit-local run waits for open
// files.
func (s stopper) ask(ctx context.Context, c helperConn) int {
	// Read now, after the handshake passed: redit-local run writes its stop
	// file before it serves, so this is the answering run's own, whole, even
	// in the moment after it began listening, or over one a killed run left
	// (RD-72).
	secret, _, secretErr := readStopFile(s.stopFile)
	if secretErr != nil {
		return sayProblem(s.errs, output.StopNoSecret(s.stopFile, secretErr, stopHint))
	}
	_ = c.raw.SetDeadline(time.Now().Add(stopReplyTimeout))
	err := c.conn.Send(proto.Message{Type: proto.TypeStop, Proof: secret})
	var reply proto.Message
	if err == nil {
		reply, err = c.conn.Receive()
	}
	switch {
	case ctx.Err() != nil:
		return exitFailed
	case proto.Reported(err, proto.CodeWrongSecret):
		return sayProblem(s.errs, output.StopSecretRefused(s.port, s.stopFile, stopHint))
	case err != nil && s.gone(ctx):
		return sayDone(
			s.out,
			output.StopDone(nil, s.sessions),
		) // it stopped meanwhile, as at another stop
	case errors.Is(err, io.EOF) || errors.Is(err, proto.ErrBadMessage):
		return sayProblem(
			s.errs,
			output.StopOther(s.port, stopHint),
		) // one from before stop closes at it
	case err != nil:
		return sayProblem(s.errs, output.StopFailed(s.port, err))
	case reply.Type == proto.TypeBusy:
		return sayProblem(s.errs, output.StopRefused(fileNames(reply.Files), s.settingsFile))
	case reply.Type != proto.TypeStopping:
		return sayProblem(s.errs, output.StopUnexpected(s.port, string(reply.Type)))
	case reply.Waits:
		return sayDone(s.out, output.StopWaiting(fileNames(reply.Files)))
	}
	return s.waitForEnd(ctx, c, fileNames(reply.Files))
}

// waitForEnd waits until redit-local run closes the connection, which it
// does once it has stopped, and says so.
func (s stopper) waitForEnd(ctx context.Context, c helperConn, names []string) int {
	_ = c.raw.SetDeadline(time.Now().Add(s.endTimeout))
	_, err := c.conn.Receive()
	switch {
	case ctx.Err() != nil:
		return exitFailed
	case err == nil || errors.Is(err, os.ErrDeadlineExceeded):
		return sayProblem(
			s.errs,
			output.StopStillRuns(s.port, int(s.endTimeout/time.Second), stopHint),
		)
	}
	return sayDone(s.out, output.StopDone(names, s.sessions))
}

// fileNames are the names a busy or stopping message gives.
func fileNames(files []proto.File) []string {
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.Path
	}
	return names
}
