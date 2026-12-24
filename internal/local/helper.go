package local

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/orderofdan/redit/internal/idle"

	"github.com/orderofdan/redit/internal/core"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// The helper's deadlines: a stranger who connects and does not finish the
// handshake within handshakeTimeout is let go, however slowly it sends; after
// it, each is the time the connection may go without moving a byte
// (idle.Conn), so a large session on a slow link takes as long as it needs: a
// redit that sends nothing of its files for openTimeout is let go, and a
// reply redit takes nothing of for sendTimeout ends the session.
const (
	handshakeTimeout = 10 * time.Second
	openTimeout      = 30 * time.Second
	sendTimeout      = 30 * time.Second
)

// A Helper is redit-local run: it answers redit's connections, opens their
// files in the editor the settings choose, and sends the edited copies back.
type Helper struct {
	Settings     Settings
	SettingsFile string
	Sessions     string // the folder that holds the session folders
	Key          []byte
	ServerKeys   string    // the folder of each server's own key (RD-67); "" holds none
	Out          io.Writer // status lines
	Errors       io.Writer // problems
	acceptSaid   time.Time // when an Accept problem was last said, by Serve's goroutine alone
	keySaidMu    sync.Mutex
	keySaid      time.Time // when a server key problem was last said
	// Notify shows a line as the system's notification, as the settings'
	// notifications choose; nil shows none.
	Notify func(text string, problem bool) error
	// notifyFailed is set once a notification failed and that was said.
	notifyFailed atomic.Bool
	// notifications, after startNotifications, holds the lines waiting to be
	// shown, so a session never waits on the system's notifications.
	notifications chan notification
	notified      sync.WaitGroup
	// stopSecret is the secret redit-local stop must send, which this run
	// wrote into its stop file; with none, no stop is taken.
	stopSecret []byte

	// editorExited, when set, hears when an editor the helper started exits.
	// Tests use it to know the fake editor has run.
	editorExited func(error)
	// handedOn is how soon after starting an editor that waits may exit and
	// still be taken as having handed the files to another program rather
	// than closed; zero means handOnTime. Tests shorten it.
	handedOn time.Duration
	// clock gives the time for the limits of sessions a minute and of
	// dropped folders; nil is time.Now. Tests move it on.
	clock func() time.Time
}

// handOnTime is how soon an editor that should wait for its window may exit
// and still be taken as having handed the files on, as the launcher of the
// Notepad from the Microsoft Store does at once, rather than as closed.
const handOnTime = 3 * time.Second

// Serve answers connections on ln until ctx ends or redit-local stop asks it
// to stop. When ctx ends, or redit-local stop asks to stop now, it closes the
// listener and every connection, and waits for their sessions to end, each
// keeping its copy. When redit-local stop asks it to wait, it opens no new
// sessions, still answers redit-local stop, and stops listening once the open
// sessions have ended as usual. If the listener fails, it says so at once,
// closes it, and waits for the sessions before returning the error.
func (h *Helper) Serve(ctx context.Context, ln net.Listener) error {
	s := newServing(ctx, ln)
	var sweeping sync.WaitGroup
	defer sweeping.Wait() // last: the cancel below ends the sweep
	defer s.cancel()
	defer s.closeAsked(h) // after every session, so redit-local stop hears the end
	var sessions sync.WaitGroup
	defer sessions.Wait()
	stop := context.AfterFunc(s.ctx, func() { _ = ln.Close() })
	defer stop()
	sweeping.Go(func() { h.sweepOld(s) })
	var pause time.Duration
	for {
		conn, err := ln.Accept()
		if s.ctx.Err() != nil || err != nil && s.hasEnded() {
			if conn != nil {
				_ = conn.Close() // accepted as the helper stopped; it gets nothing
			}
			return nil
		}
		if err != nil && passing(err) {
			pause = h.waitToAccept(s.ctx, pause, err)
			continue
		}
		pause = 0
		if err != nil {
			_ = ln.Close() // no more connections, so new ones are refused, not left waiting
			h.problemLine(output.AcceptFailed(err))
			return fmt.Errorf("accept a connection: %w", err)
		}
		sessions.Go(func() { h.serve(s, conn) })
	}
}

// sweepOld removes old session folders while the helper runs, as Run does
// at its start, so a helper that runs for weeks keeps none older than 14
// days (RD-65.7): it looks once an hour, on the clock that stops while the
// computer sleeps, and removes only while no session is open, so no folder
// it removes is in use. A failure is said once, until it changes. It ends
// with the helper.
func (h *Helper) sweepOld(s *serving) {
	ticker := time.NewTicker(sweepLook)
	defer ticker.Stop()
	said := ""
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
		}
		if !s.idle() {
			continue
		}
		err := RemoveOld(h.Sessions, h.now())
		if err != nil && err.Error() != said {
			h.problemLine(output.OldNotRemoved(h.Sessions, err))
		}
		said = ""
		if err != nil {
			said = err.Error()
		}
	}
}

// sweepLook is how often sweepOld looks for old session folders.
const sweepLook = time.Hour

// passing says whether an Accept error passes, as running out of file
// handles does while connections end (RD-65.6).
func passing(err error) bool {
	return slices.ContainsFunc(acceptPassing, func(e error) bool { return errors.Is(err, e) })
}

// waitToAccept pauses before the next Accept after one that failed for a
// while, twice as long each time up to a second, saying the problem at most
// once a minute, since near the limit failures and successes take turns,
// and gives the pause it waited.
func (h *Helper) waitToAccept(ctx context.Context, pause time.Duration, err error) time.Duration {
	if now := time.Now(); now.Sub(h.acceptSaid) >= time.Minute {
		h.acceptSaid = now
		h.problemLine(output.AcceptFailing(err))
	}
	pause = min(max(2*pause, 5*time.Millisecond), time.Second)
	timer := time.NewTimer(pause)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
	return pause
}

// serve runs one connection: the handshake, then one session, or a stop.
// While stopping, the helper closes connections still in the handshake.
func (h *Helper) serve(s *serving, accepted net.Conn) {
	raw := idle.New(accepted)
	stop := context.AfterFunc(s.ctx, func() { _ = raw.Close() })
	g := greeting{release: func() {}}
	ok := s.greet(raw)
	if ok {
		g, ok = h.greet(s, raw)
		s.greeted(raw)
	}
	defer g.release() // at the latest; a session lets its place go once its files are on disk
	conn, m := g.conn, g.message
	if ok && m.Type == proto.TypeStop {
		g.release() // a stop carries no files to write
		if stop() { // the connection is still open: the stop keeps it
			h.stopAsked(s, conn, raw, m.Proof)
		}
		return
	}
	defer raw.Close() //nolint:errcheck // the session's outcome is decided; closing changes nothing.
	defer stop()
	if ok {
		h.session(s, conn, raw, m, g.release)
	}
}

// A greeting is what a connection that passed the handshake asked for, and
// the release of the opening place its message took, if any, which holds the
// files it carries until they are written into the session's folder (RD-64,
// RD-89).
type greeting struct {
	conn    *proto.Conn
	message proto.Message
	release func()
}

// session runs one session: it opens the files, answers redit until the
// session ends, and keeps or removes the copies.
func (h *Helper) session(
	s *serving,
	conn *proto.Conn,
	raw *idle.Conn,
	open proto.Message,
	release func(),
) {
	paths := fileNames(open.Files)
	names := core.DisplayNames(paths) // as redit names them
	out := &sender{raw: raw, conn: conn}
	record, full := s.begin(displayPaths(output.FromServer(names, open.Host)))
	if record != nil {
		defer s.finished(record)
	}
	if line, refused := h.refusal(s, record != nil, full, names, open.Host); refused {
		if line != "" {
			h.problemLine(line)
		}
		// redit reports it either way
		_ = out.send(proto.Message{Type: proto.TypeError, Code: proto.CodeNotOpened})
		return
	}
	o, err := h.open(open, paths, names)
	open.Files = nil // the copies hold them now, so a running session holds no message (RD-64)
	release()        // and the files are on disk, so the opening place goes (RD-89)
	if err != nil {
		h.openProblem(err, names)
		// redit reports it either way
		_ = out.send(proto.Message{Type: proto.TypeError, Code: proto.CodeNotOpened})
		return
	}
	outcome := proto.Outcome("")
	opened := proto.Message{Type: proto.TypeOpened, Editor: o.editor.Display, Waits: o.editor.waits}
	if out.send(opened) == nil {
		h.say(output.HelperOpened(names, open.Host, o.editor.Display))
		answered := make(chan struct{})
		go h.tellClosed(out, o, names, open.Host, answered)
		outcome = h.answer(out, conn, o.session, names)
		close(answered)
	}
	h.finish(s.ctx, o.session, names, open.Host, outcome)
}

// keyFor is the helper's key lookup for the KeyID that starts redit's
// challenge: a server's own key from ServerKeys, whose server's name it puts
// in server, so the session is named by the key that passed, not by the
// host the server says (RD-67); for any other KeyID, as redit-local stop and
// doctor send, this computer's key, with which greet opens no session. A
// server's key file it cannot use is said, and this computer's key is tried
// instead, which then does not prove.
func (h *Helper) keyFor(server *string) func(id string) []byte {
	return func(id string) []byte {
		if h.ServerKeys == "" {
			return h.Key
		}
		sk, err := readServerKey(h.ServerKeys, id)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return h.Key
		case err != nil:
			h.serverKeyProblem(serverKeyPath(h.ServerKeys, id), err)
			return h.Key
		}
		*server = sk.host
		return sk.key
	}
}

// serverKeyProblem says a server's key file the helper cannot use, at most
// once a minute, as any connection, a stranger's too, can make it look.
func (h *Helper) serverKeyProblem(file string, err error) {
	h.keySaidMu.Lock()
	defer h.keySaidMu.Unlock()
	if now := h.now(); now.Sub(h.keySaid) >= time.Minute {
		h.keySaid = now
		h.problemLine(output.ServerKeyUnusable(file, errors.Is(err, errKeyNotPrivate), err))
	}
}

// greet runs the handshake, then reads the files to open, or redit-local
// stop's request, each under a deadline. A wrong key or another version is reported; anything else from a
// program that did not pass the handshake is ignored.
func (h *Helper) greet(s *serving, raw *idle.Conn) (greeting, bool) {
	none := greeting{release: func() {}}
	if raw.Within(handshakeTimeout) != nil { // small messages, from anyone: one deadline for all
		return none, false
	}
	server := ""
	conn, err := proto.HandshakeHelper(raw, h.keyFor(&server), rand.Reader)
	if version, ok := errors.AsType[*proto.VersionError](err); ok {
		h.problemLine(output.HelperVersion(version))
	} else if errors.Is(err, proto.ErrWrongKey) {
		h.problemLine(output.HelperWrongKey())
	}
	if err != nil || raw.Wait(openTimeout) != nil {
		return none, false
	}
	m, release, err := s.receiveOpen(conn)
	if errors.Is(err, proto.ErrNotAdmitted) {
		_ = conn.Send(proto.Message{Type: proto.TypeError, Code: proto.CodeOpeningFull})
	}
	wanted := m.Type == proto.TypeOpen || m.Type == proto.TypeStop
	if err != nil || !wanted || raw.Wait(0) != nil {
		release() // nothing goes on to hold the message
		return none, false
	}
	if m.Type == proto.TypeOpen && server == "" {
		// This computer's own key, which only redit-local stop and doctor
		// use; a server holds a key of its own and is named by it (RD-67).
		h.problemLine(output.HelperNoServerKey(core.DisplayNames(fileNames(m.Files)), m.Host))
		_ = conn.Send(proto.Message{Type: proto.TypeError, Code: proto.CodeWrongKey})
		release()
		return none, false
	}
	m.Host = server // the key that passed names the server, whatever it says (RD-67)
	return greeting{conn: conn, message: m, release: release}, true
}

// receiveOpen receives redit's open message, or redit-local stop's: a large
// one only while one of maxOpening places is free (RD-64), and
// ErrNotAdmitted when none is. The place is held until release, which the
// session calls once the files are written into its folder, so the helper
// never holds more than maxOpening large messages (RD-89); release may be
// called more than once.
func (s *serving) receiveOpen(conn *proto.Conn) (proto.Message, func(), error) {
	admitted := false
	m, err := conn.ReceiveAdmitted(func() bool {
		select {
		case s.opening <- struct{}{}:
			admitted = true
		default:
		}
		return admitted
	})
	if !admitted {
		return m, func() {}, err
	}
	return m, sync.OnceFunc(func() { <-s.opening }), err
}

// An openSession is a session's folder, the editor that opened its files,
// and a channel that gets how that editor, one that waits, ended, once its
// window closed after the hand-on time: nil, or its problem.
type openSession struct {
	session *Session
	editor  EditorRule
	closed  <-chan error
}

// now is the time by the helper's clock.
func (h *Helper) now() time.Time {
	if h.clock != nil {
		return h.clock()
	}
	return time.Now()
}

// refusal says whether the helper opens no new session, and the line that
// says why, if any: it already runs as many as it may, it is stopping, as
// many began in the last minute as it lets in, said once each time that is
// reached, or as many sessions whose connection dropped have left their
// copies as it keeps waiting.
func (h *Helper) refusal(s *serving, begun, full bool, names []string, host string) (string, bool) {
	switch {
	case full:
		return output.HelperNotOpenedTooMany(names, host, maxSessions), true
	case !begun:
		return output.HelperNotOpenedStopping(names, host), true
	case s.ctx.Err() != nil:
		return "", true
	}
	if ok, speak := s.admit(h.now()); !ok {
		if speak {
			return output.HelperNotOpenedTooFast(names, host, maxPerMinute), true
		}
		return "", true // said when the limit was reached
	}
	if CountDropped(h.Sessions, h.now()) >= maxDropped {
		return output.HelperNotOpenedDropped(names, host, maxDropped, h.Sessions), true
	}
	return "", false
}

// open makes the session's folder, writes the files and starts the editor. A
// session that does not open leaves no folder, since nothing was edited yet,
// unless an editor started before a later start failed: that editor may still
// save its copy, so the folder stays, for RemoveOld, and the helper says
// where the copies are and that nothing is written from them.
func (h *Helper) open(m proto.Message, paths, names []string) (openSession, error) {
	s, err := NewSession(h.Sessions, m.Host, paths, time.Now())
	if err != nil {
		return openSession{}, err
	}
	editor := h.editorFor(m)
	for i, f := range m.Files {
		if err = s.Write(i, f.Content); err != nil {
			break
		}
	}
	var wait func() error
	if err == nil {
		wait, err = editor.Start(s.Files, h.Settings.WindowPerFile)
	}
	closed := make(chan error, 1) // collect never waits for a session that ended
	if wait != nil {
		go h.collect(wait, editor.waits, closed)
	}
	switch {
	case err != nil && wait == nil:
		_ = s.Remove() // a failure leaves the copies for RemoveOld
		return openSession{}, err
	case err != nil:
		h.keep(s, names, output.KeptNotAllOpened)
		return openSession{}, err
	}
	return openSession{session: s, editor: editor, closed: closed}, nil
}

// editorFor is the editor that opens a session's files: the chosen one,
// starting at redit's line when it can and the session has one file. Not for
// several: Notepad++'s manual does not say which file -n applies to, and
// systemctl sends no line for several.
func (h *Helper) editorFor(m proto.Message) EditorRule {
	editor := h.Settings.ChosenEditor()
	if len(m.Files) == 1 {
		editor = editor.AtLine(m.Line)
	}
	return editor
}

// collect waits for the editors of a session to end. For an editor that
// waits, that is its window closing, and closed gets how it ended, unless it
// came within the hand-on time, as a launcher that hands the files on ends.
func (h *Helper) collect(wait func() error, waits bool, closed chan<- error) {
	started := time.Now()
	err := wait()
	if waits && time.Since(started) >= cmp.Or(h.handedOn, handOnTime) {
		closed <- err
	}
	if h.editorExited != nil {
		h.editorExited(err)
	}
}

// tellClosed tells redit, once, that the editor that waits has closed, so it
// applies (decision 0005, Update 2026-12-20), unless the session ended first;
// an editor that ended with a problem, as when it crashed or was forced to
// quit, applies nothing on its own: while redit still asks, the helper says
// that its question decides (RD-63).
func (h *Helper) tellClosed(
	out *sender,
	o openSession,
	names []string,
	host string,
	answered <-chan struct{},
) {
	select {
	case err := <-o.closed:
		if err == nil {
			_ = out.send(
				proto.Message{Type: proto.TypeClosed},
			) // a session that ended takes nothing
			return
		}
		select {
		case <-answered: // no question is left
		default:
			h.problemLine(
				output.HelperEditorFailed(names, host, o.editor.Display, editorStatus(err)),
			)
		}
	case <-answered:
	}
}

// editorStatus is the exit status of the first editor process that failed,
// or -1 when it has none, as when a signal ended it or waiting for it failed;
// unlike exitStatus, a signal is not taken as ssh's 255.
func editorStatus(err error) int {
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode()
	}
	return -1
}

// answer sends the edited copies whenever redit fetches them, until redit
// says how the session ended. A connection that ends first gives no outcome.
func (h *Helper) answer(out *sender, conn *proto.Conn, s *Session, names []string) proto.Outcome {
	for {
		m, err := conn.ReceiveSmall() // redit sends no files after its open message (RD-64)
		if err != nil {
			return ""
		}
		switch m.Type {
		case proto.TypeFetch:
			if out.send(h.fetch(s, names)) != nil {
				return ""
			}
		case proto.TypeDone:
			return m.Outcome
		default:
			return proto.OutcomeFailed
		}
	}
}

// fetch reads the edited copies, or says why it cannot; redit then asks the
// user again.
func (h *Helper) fetch(s *Session, names []string) proto.Message {
	files := make([]proto.File, len(s.Files))
	total := 0
	for i := range s.Files {
		content, err := s.Read(i)
		if err != nil {
			h.problemLine(output.HelperNotRead(names[i], s.Files[i], err))
			return proto.Message{Type: proto.TypeError, Code: proto.CodeNotRead}
		}
		files[i] = proto.File{Path: names[i], Content: content}
		total += len(content)
	}
	if total > proto.MaxTotalSize { // each fits, but together they are more than one message holds
		h.problemLine(output.HelperTooMuch(names))
		return proto.Message{Type: proto.TypeError, Code: proto.CodeNotRead}
	}
	return proto.Message{Type: proto.TypeContent, Files: files}
}

// A sender sends a session's messages one at a time: redit's answers and the
// editor's close come from different goroutines.
type sender struct {
	mu   sync.Mutex
	raw  *idle.Conn
	conn *proto.Conn
}

// send sends one message, ending it when redit takes nothing of it for
// sendTimeout, so a stalled connection cannot hold the session forever.
func (s *sender) send(m proto.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.raw.WaitWrites(sendTimeout); err != nil {
		return err
	}
	return s.conn.Send(m)
}

// finish removes the copies after a session that saved or changed nothing,
// and keeps them, saying where and why, after any other end.
func (h *Helper) finish(
	ctx context.Context,
	s *Session,
	names []string,
	host string,
	outcome proto.Outcome,
) {
	if outcome != proto.OutcomeSaved && outcome != proto.OutcomeUnchanged {
		why := keptBecause(ctx, outcome)
		if why == output.KeptConnectionEnded {
			_ = s.MarkDropped() // unmarked, it is not counted, as the copies stay either way
		}
		h.keep(s, names, why)
		return
	}
	removeErr := s.Remove()
	// Said even when the removal failed: the session itself ended well.
	h.say(output.HelperFinished(names, host, outcome == proto.OutcomeSaved))
	if removeErr != nil {
		h.problemLine(output.HelperNotRemoved(names, s.Dir, removeErr))
	}
}

// keep lets go of a session whose copies stay, says in its folder why, and
// says where they are.
func (h *Helper) keep(s *Session, names []string, why output.KeptBecause) {
	kept := s.about
	kept.Open, kept.Kept = false, keptWords[why]
	// When this fails the folder still says open, so redit-local sessions
	// leaves it alone until the next redit-local run starts.
	_ = s.Describe(kept)
	_ = s.Close() // the folder stays; only the handle goes
	h.say(output.HelperKept(names, s.Files, why))
}

// keptBecause is why a session keeps its copies: redit's outcome, the
// helper's stop, or a connection that ended without one.
func keptBecause(ctx context.Context, outcome proto.Outcome) output.KeptBecause {
	switch {
	case outcome == proto.OutcomeCancelled:
		return output.KeptCancelled
	case outcome == proto.OutcomeFailed:
		return output.KeptFailed
	case ctx.Err() != nil:
		return output.KeptStopped
	default:
		return output.KeptConnectionEnded
	}
}

// openProblem says why a session could not open.
func (h *Helper) openProblem(err error, names []string) {
	if launchErr, ok := errors.AsType[*LaunchError](err); ok {
		h.problemLine(launchErr.Problem(h.SettingsFile))
		return
	}
	h.problemLine(output.HelperNotOpened(names, h.Sessions, err))
}

func (h *Helper) say(line string) {
	_ = output.Say(h.Out, line) // the console is gone if this fails; the session goes on
	if h.Settings.Notifications == notifyAll {
		h.notify(line, false)
	}
}

func (h *Helper) problemLine(line string) {
	_ = output.Say(h.Errors, line)              // as for say
	if h.Settings.Notifications != notifyNone { // problems, the default, even before settings are read
		h.notify(line, true)
	}
}

// A notification is a line to show, and whether it is a problem.
type notification struct {
	text    string
	problem bool
}

// notificationsWaiting is how many lines may wait to be shown; more are
// dropped from the notifications only, as every line is still in the window
// and the log.
const notificationsWaiting = 16

// notify shows a line as a notification: through the queue once
// startNotifications has run, so the caller never waits, else at once.
func (h *Helper) notify(line string, problem bool) {
	if h.Notify == nil {
		return
	}
	n := notification{line, problem}
	if h.notifications == nil {
		h.show(n)
		return
	}
	select {
	case h.notifications <- n:
	default: // a full queue drops the line, which is in the window and the log
	}
}

// startNotifications shows the lines notify queues, one at a time, until
// stopNotifications.
func (h *Helper) startNotifications() {
	h.notifications = make(chan notification, notificationsWaiting)
	h.notified.Go(func() {
		for n := range h.notifications {
			h.show(n)
		}
	})
}

// stopNotifications shows the lines still waiting, for at most wait, so a
// problem said just before redit-local run ends is still shown; nothing may
// call notify after it.
func (h *Helper) stopNotifications(wait time.Duration) {
	close(h.notifications)
	done := make(chan struct{})
	go func() {
		h.notified.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(wait):
	}
}

// show shows one notification; the first failure is said in the window and
// the log, never as a notification, and the next are not.
func (h *Helper) show(n notification) {
	if err := h.Notify(n.text, n.problem); err != nil && !h.notifyFailed.Swap(true) {
		_ = output.Say(h.Errors, output.NotifyFailed(err, notifyHint)) // as for say
	}
}
