package local

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/orderofdan/redit/internal/core"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// The helper's deadlines: a stranger who connects and says nothing, or a redit
// that passes the handshake and never sends its files, is let go, and a reply
// redit does not take within sendTimeout ends the session.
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
	Out          io.Writer // status lines
	Errors       io.Writer // problems

	// editorExited, when set, hears when an editor the helper started exits.
	// Tests use it to know the fake editor has run.
	editorExited func(error)
}

// Serve answers connections on ln until ctx ends. Then it closes the listener
// and every connection, and waits for their sessions to end, each keeping its
// copy. If the listener fails, it says so at once, closes it, and waits for
// the sessions before returning the error.
func (h *Helper) Serve(ctx context.Context, ln net.Listener) error {
	var sessions sync.WaitGroup
	defer sessions.Wait()
	stop := context.AfterFunc(ctx, func() { _ = ln.Close() })
	defer stop()
	for {
		conn, err := ln.Accept()
		if ctx.Err() != nil {
			if conn != nil {
				_ = conn.Close() // accepted as the helper stopped; it gets nothing
			}
			return nil
		}
		if err != nil {
			_ = ln.Close() // no more connections, so new ones are refused, not left waiting
			h.problemLine(output.AcceptFailed(err))
			return fmt.Errorf("accept a connection: %w", err)
		}
		sessions.Go(func() { h.serve(ctx, conn) })
	}
}

// serve runs one connection: the handshake, then one session.
func (h *Helper) serve(ctx context.Context, raw net.Conn) {
	defer raw.Close() //nolint:errcheck // the session's outcome is decided; closing changes nothing.
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	defer stop()
	conn, open, ok := h.greet(raw)
	if !ok {
		return
	}
	paths := make([]string, len(open.Files))
	for i, f := range open.Files {
		paths[i] = f.Path
	}
	names := core.DisplayNames(paths) // as redit names them
	s, editor, err := h.open(open, paths, names)
	if err != nil {
		h.openProblem(err, names)
		_ = send(
			raw,
			conn,
			proto.Message{Type: proto.TypeError, Code: proto.CodeNotOpened},
		) // redit reports it either way
		return
	}
	outcome := proto.Outcome("")
	if send(raw, conn, proto.Message{Type: proto.TypeOpened, Editor: editor.Display}) == nil {
		h.say(output.HelperOpened(names, open.Host, editor.Display))
		outcome = h.answer(raw, conn, s, names)
	}
	h.finish(ctx, s, names, open.Host, outcome)
}

// greet runs the handshake, then reads the files to open, each under a
// deadline. A wrong key or another version is reported; anything else from a
// program that did not pass the handshake is ignored.
func (h *Helper) greet(raw net.Conn) (*proto.Conn, proto.Message, bool) {
	if raw.SetDeadline(time.Now().Add(handshakeTimeout)) != nil {
		return nil, proto.Message{}, false
	}
	conn, err := proto.HandshakeHelper(raw, h.Key, rand.Reader)
	if version, ok := errors.AsType[*proto.VersionError](err); ok {
		h.problemLine(output.HelperVersion(version))
	} else if errors.Is(err, proto.ErrWrongKey) {
		h.problemLine(output.HelperWrongKey())
	}
	if err != nil || raw.SetDeadline(time.Now().Add(openTimeout)) != nil {
		return nil, proto.Message{}, false
	}
	open, err := conn.Receive()
	if err != nil || open.Type != proto.TypeOpen || len(open.Files) == 0 ||
		raw.SetDeadline(time.Time{}) != nil {
		return nil, proto.Message{}, false
	}
	return conn, open, true
}

// open makes the session's folder, writes the files and starts the editor. A
// session that does not open leaves no folder, since nothing was edited yet,
// unless an editor started before a later start failed: that editor may still
// save its copy, so the folder stays, for RemoveOld, and the helper says
// where the copies are and that nothing is written from them.
func (h *Helper) open(m proto.Message, paths, names []string) (*Session, EditorRule, error) {
	s, err := NewSession(h.Sessions, paths, time.Now())
	if err != nil {
		return nil, EditorRule{}, err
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
	if wait != nil {
		go h.collect(wait)
	}
	switch {
	case err != nil && wait == nil:
		_ = s.Remove() // a failure leaves the copies for RemoveOld
		return nil, EditorRule{}, err
	case err != nil:
		_ = s.Close() // the folder stays; only the handle goes
		h.say(output.HelperKept(names, s.Files, output.KeptNotAllOpened))
		return nil, EditorRule{}, err
	}
	return s, editor, nil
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

// collect waits for the editors of a session to end. The helper does not
// wait for the editor until M3; this only collects it when it closes, and its
// exit status means nothing to the session.
func (h *Helper) collect(wait func() error) {
	err := wait()
	if h.editorExited != nil {
		h.editorExited(err)
	}
}

// answer sends the edited copies whenever redit fetches them, until redit
// says how the session ended. A connection that ends first gives no outcome.
func (h *Helper) answer(raw net.Conn, conn *proto.Conn, s *Session, names []string) proto.Outcome {
	for {
		m, err := conn.Receive()
		if err != nil {
			return ""
		}
		switch m.Type {
		case proto.TypeFetch:
			if send(raw, conn, h.fetch(s, names)) != nil {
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

// send sends one message, giving redit sendTimeout to take it, so a stalled
// connection cannot hold the session forever.
func send(raw net.Conn, conn *proto.Conn, m proto.Message) error {
	if err := raw.SetWriteDeadline(time.Now().Add(sendTimeout)); err != nil {
		return err //nolint:wrapcheck // only tells the session to end.
	}
	return conn.Send(m)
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
		_ = s.Close() // the folder stays; only the handle goes
		h.say(output.HelperKept(names, s.Files, keptBecause(ctx, outcome)))
		return
	}
	removeErr := s.Remove()
	// Said even when the removal failed: the session itself ended well.
	h.say(output.HelperFinished(names, host, outcome == proto.OutcomeSaved))
	if removeErr != nil {
		h.problemLine(output.HelperNotRemoved(names, s.Dir, removeErr))
	}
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
}

func (h *Helper) problemLine(line string) {
	_ = output.Say(h.Errors, line) // as for say
}
