package remote

import (
	"cmp"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// How long redit waits for the helper: to open the editor, to return the
// edited content, and to take the last message.
const (
	openTimeout   = time.Minute
	fetchTimeout  = 30 * time.Second
	finishTimeout = 3 * time.Second
)

// Exit statuses (decision 0004): 0 when the change was written or nothing
// changed, 1 for cancel and every failure.
const (
	exitOK     = 0
	exitFailed = 1
)

// Editor is one run of redit as an editor: where its files are, the terminal
// it asks on and prints status lines to, where problems go, the signals that
// cancel, the server's name for the helper to show, and the terminal editor
// that stands in when no redit-local answers.
type Editor struct {
	Places Places
	TTY    *os.File
	Errors io.Writer
	Stop   <-chan os.Signal
	Host   string
	// FindFallback chooses the terminal editor to run when no redit-local
	// answers, and Exec runs it in redit's place, returning only when it
	// could not.
	FindFallback func() (string, error)
	Exec         func(program string, args []string) error
	// handshake is how long a socket has to pass the handshake; zero means
	// handshakeTimeout. Tests shorten it, so a silent socket takes no seconds.
	handshake time.Duration
}

// Edit runs one session for the files on the command line and returns the
// exit status. A file is written only when the user applied and its content
// changed. The first signal on Stop cancels whatever the session is doing:
// the question, waiting for the helper, or a write about to start. When no
// helper answers, a terminal editor takes the files instead, before redit's
// own limits on them, which belong to the way to redit-local.
func (ed Editor) Edit(ctx context.Context, args []string) int {
	parsed, err := core.ParseArgs(args)
	if err != nil {
		return ed.problem(output.Problem("", err))
	}
	names := make([]string, 0, len(parsed.Files))
	for _, file := range parsed.Files {
		names = append(names, filepath.Base(file))
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-ed.Stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	conn, raw, err := Connect(ctx, ed.Places, cmp.Or(ed.handshake, handshakeTimeout))
	if ctx.Err() != nil { // a signal came while redit was connecting
		if err == nil {
			_ = raw.Close()
		}
		ed.say(output.Cancelled(names))
		return exitFailed
	}
	if errors.Is(err, ErrNoHelper) {
		return ed.fallback(ctx, names, args)
	}
	if err != nil {
		return ed.problem(ConnectProblem(err))
	}
	defer raw.Close() //nolint:errcheck // the session's outcome is decided; closing adds nothing.
	return ed.withHelper(ctx, conn, raw, parsed)
}

// withHelper edits the file through the helper that answered, after checking
// that redit can: one file, which exists and is a text file it may write.
func (ed Editor) withHelper(
	ctx context.Context,
	conn *proto.Conn,
	raw net.Conn,
	parsed core.Args,
) int {
	if len(parsed.Files) > 1 {
		return ed.problem(output.OneFileOnly())
	}
	file := parsed.Files[0]
	original, err := readOriginal(file)
	if err != nil {
		return ed.problem(FileProblem(file, err))
	}
	s := session{ed: ed, ctx: ctx, conn: conn, raw: raw, file: file, original: original}
	return s.run(parsed.Line)
}

// readOriginal reads a file to edit, refusing before anything is sent a file
// that is missing, a folder, special, too large, not writable or not text.
func readOriginal(file string) ([]byte, error) {
	info, err := os.Stat(file)
	switch {
	case err != nil:
		return nil, err //nolint:wrapcheck // FileProblem reads it as it is.
	case info.IsDir():
		return nil, ErrFolder
	case !info.Mode().IsRegular():
		return nil, ErrNotRegular
	case info.Size() > proto.MaxFileSize:
		return nil, core.ErrTooLarge
	}
	err = writable(file)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(file) //nolint:gosec // G304: the file the user asked redit to edit.
	if err != nil {
		return nil, err //nolint:wrapcheck // FileProblem reads it as it is.
	}
	return content, core.Editable(content)
}

func (ed Editor) problem(line string) int {
	_ = output.Say(ed.Errors, line) // nowhere else to report it
	return exitFailed
}

func (ed Editor) say(line string) {
	_ = output.Say(ed.TTY, line) // the terminal is gone if this fails, and the answer decides
}

// session is one file sent to a helper that passed the handshake.
type session struct {
	ed         Editor
	ctx        context.Context //nolint:containedctx // the session's lifetime, ended by a signal.
	conn       *proto.Conn
	raw        net.Conn
	file       string
	original   []byte
	askedTwice bool
}

func (s *session) name() string { return filepath.Base(s.file) }

// run sends the file, then asks until the user decides.
func (s *session) run(line int) int {
	open := proto.Message{
		Type: proto.TypeOpen, Host: proto.Printable(s.ed.Host), Line: line,
		Files: []proto.File{{Path: displayPath(s.file), Content: s.original}},
	}
	opened, err := s.exchange(open, openTimeout, proto.TypeOpened)
	if err != nil {
		if s.ctx.Err() != nil {
			return s.cancel()
		}
		s.finish(proto.OutcomeFailed)
		return s.ed.problem(OpenProblem(s.name(), err))
	}
	s.ed.say(output.Opened([]string{s.name()}, opened.Editor))
	for {
		answer, err := Ask(s.ed.TTY, s.ctx.Done())
		if err != nil {
			return s.fail(err)
		}
		if answer != core.Apply {
			return s.cancel()
		}
		if status, done := s.apply(); done {
			return status
		}
	}
}

// apply fetches the edited content and writes it when it changed. It returns
// done false when the user is asked again: nothing changed the first time, or
// the edited copy is not text.
func (s *session) apply() (int, bool) {
	content, err := s.exchange(
		proto.Message{Type: proto.TypeFetch},
		fetchTimeout,
		proto.TypeContent,
	)
	if err == nil && len(content.Files) != 1 {
		err = proto.ErrBadMessage
	}
	if proto.Reported(err, proto.CodeNotRead) {
		s.ed.problem(output.CopyNotRead(s.name())) // the copy may be fixed, as when it is not text
		return 0, false
	}
	if err != nil {
		return s.fail(err), true
	}
	if s.ctx.Err() != nil { // a signal came while the content was on its way
		return s.cancel(), true
	}
	decision, err := core.Decide(s.original, content.Files[0].Content)
	switch {
	case err != nil:
		s.ed.problem(output.EditedNotText(s.name(), err))
		return 0, false
	case !decision.Changed && !s.askedTwice:
		s.askedTwice = true
		s.ed.say(output.NothingChanged([]string{s.name()}))
		return 0, false
	case !decision.Changed:
		s.finish(proto.OutcomeUnchanged)
		s.ed.say(output.Unchanged([]string{s.name()}))
		return exitOK, true
	}
	if err := WriteInPlace(s.file, decision.Content, s.ed.Places.Copies); err != nil {
		s.finish(proto.OutcomeFailed)
		return s.ed.problem(WriteProblem(s.file, err)), true
	}
	s.finish(proto.OutcomeSaved)
	s.ed.say(output.Saved(s.name(), decision.Repairs))
	return exitOK, true
}

// exchange sends a message and waits, up to the timeout or until a signal
// cancels the session, for a reply of the wanted type.
func (s *session) exchange(
	m proto.Message,
	timeout time.Duration,
	want proto.Type,
) (proto.Message, error) {
	if err := s.raw.SetDeadline(time.Now().Add(timeout)); err != nil {
		return proto.Message{}, err //nolint:wrapcheck // read by the session's problem lines.
	}
	// A signal ends the wait at once. Before returning, the exchange waits for
	// that to have happened, so it cannot cut short the next deadline.
	ended := make(chan struct{})
	stopWaiting := context.AfterFunc(s.ctx, func() {
		defer close(ended)
		_ = s.raw.SetDeadline(time.Now())
	})
	defer func() {
		if !stopWaiting() {
			<-ended
		}
	}()
	err := s.conn.Send(m)
	var reply proto.Message
	if err == nil {
		reply, err = s.conn.Receive()
	}
	if err == nil && reply.Type != want {
		err = proto.ErrBadMessage
	}
	return reply, err
}

// finish tells the helper how the session ended, so it keeps or deletes the
// edited copy. The outcome is already decided, so a helper that is gone, or
// stopped reading, changes nothing: the message gets a few seconds at most.
func (s *session) finish(outcome proto.Outcome) {
	if s.raw.SetDeadline(time.Now().Add(finishTimeout)) == nil {
		_ = s.conn.Send(proto.Message{Type: proto.TypeDone, Outcome: outcome})
	}
}

// cancel ends the session without writing, by the user's choice or a signal.
func (s *session) cancel() int {
	s.finish(proto.OutcomeCancelled)
	s.ed.say(output.Cancelled([]string{s.name()}))
	return exitFailed
}

// fail ends the session after an error: nothing is written, and the helper
// keeps the edited copy. A signal that ended a wait is a cancel.
func (s *session) fail(err error) int {
	if s.ctx.Err() != nil {
		return s.cancel()
	}
	s.finish(proto.OutcomeFailed)
	return s.ed.problem(SessionProblem(s.name(), err))
}

// displayPath is the file's absolute path for the helper to show, made
// printable and short enough as the protocol requires.
func displayPath(file string) string {
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	return proto.DisplayPath(file)
}
