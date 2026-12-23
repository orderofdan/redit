package local

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// unlinkWait is how long the root script waits, after reloading sshd, for a
// new login to prove that logins still work.
const unlinkWait = 60

// proveWait is how long the new login may take; less than unlinkWait.
const proveWait = 40 * time.Second

// A rootServer runs a script as root on the server through sudo, with the
// user's terminal, so sudo's own prompt asks for the password there; what the
// server prints goes to out as it comes, but for the lines the script marks,
// which go to line instead. It proves a new login works with a connection of
// its own that asks nothing. Setup's SSH is one; tests replace it.
type rootServer interface {
	RunAsRoot(
		script string,
		out io.Writer,
		line func(string),
	) error // the user's Ctrl+C ends it, not a context
	Prove(ctx context.Context, script string) error
}

// unlink offers, after setup's own changes, to let sshd replace a socket file
// an earlier connection left, for the user (RD-4.6); it does not count toward
// setup being done, since it needs root. In doctor it only says what a user
// can see: whether setup's drop-in is there.
func (s *Setup) unlink(ctx context.Context, p core.Probe) {
	root, canRoot := s.Server.(rootServer)
	goos, _ := core.ServerSystem(p.System)
	switch {
	case s.cancelled || ctx.Err() != nil:
	case s.Check:
		s.say(output.DoctorUnlink(s.Host, p.User, p.Unlink, goos == "linux"))
	case p.Unlink == core.UnlinkYes || !canRoot:
	case !core.UnlinkUserOK(p.User):
		s.say(output.UnlinkUserNotOK(s.Host))
	case goos != "linux":
		s.say(output.UnlinkNotLinux(s.Host, p.User, p.System))
	case !p.Sudo:
		s.say(output.UnlinkNoSudo(s.Host, p.User))
	case s.ask(ctx, output.UnlinkQuestion(s.Host, p.User), false):
		s.say(s.runUnlink(ctx, root, p))
	}
}

// runUnlink runs the root script and gives the line that says how it went.
// When the script says it reloaded sshd, a new login writes the nonce it
// waits for, in a file the script then removes as the user.
func (s *Setup) runUnlink(ctx context.Context, root rootServer, p core.Probe) string {
	nonce := randomID()
	okFile := p.Home + "/" + core.ServerReditDir + "/unlink-ok"
	script, err := core.UnlinkScript(core.UnlinkStepFor(p.User, nonce, okFile, unlinkWait))
	if err != nil {
		return output.UnlinkUserNotOK(s.Host)
	}
	var mu sync.Mutex
	last := ""
	ran := root.RunAsRoot(script, s.Out, func(line string) {
		word, rest := core.UnlinkWord(line)
		mu.Lock()
		last = word
		mu.Unlock()
		if word == core.UnlinkReloaded && rest == nonce {
			_ = output.SayRaw(
				s.Out,
				output.UnlinkChecking(s.Host, unlinkWait),
			) // ssh keeps the terminal raw
			proving, cancel := context.WithTimeout(ctx, proveWait)
			defer cancel()
			proof := "umask 077; mkdir -p ~/" + core.ServerReditDir + " && printf %s " + nonce + " > " +
				core.ShellQuote(
					okFile,
				)
			_ = root.Prove(
				proving,
				proof,
			) // when it fails, the script undoes the change and says so
		}
	})
	mu.Lock()
	defer mu.Unlock()
	switch {
	case last != "" && last != core.UnlinkReloaded:
		return output.UnlinkResult(s.Host, p.User, last, unlinkWait)
	case last == "" && ran != nil && !lostConnection(ran):
		return output.UnlinkNotRun(s.Host)
	}
	return output.UnlinkLost(s.Host)
}

// lostConnection says whether ssh failed itself, or was ended, rather than
// the command it ran failing, such as sudo refusing.
func lostConnection(err error) bool {
	failed, ok := errors.AsType[*SSHError](err)
	return !ok || failed.ExitCode == sshFailed
}

// markedLines passes what it is written to out as it comes, so a prompt
// without a line break is heard at once, but holds a line while it may be
// one the root script marks, or an empty one, and gives a marked line to line
// instead of out and drops an empty one, which a screen reader would read as
// blank: the script starts each marked line on a line of its own.
type markedLines struct {
	out  io.Writer
	line func(string)
	held []byte // the start of the current line, while it may be marked or empty
	pass bool   // the current line is neither; pass the rest of it
}

func (m *markedLines) Write(p []byte) (int, error) {
	var through bytes.Buffer
	for _, c := range p {
		if m.pass {
			through.WriteByte(c)
		} else if marked := m.hold(c, &through); marked != "" {
			// What came before it first, since line may take a while.
			if _, err := m.out.Write(through.Bytes()); err != nil {
				return 0, err //nolint:wrapcheck // the terminal's own error
			}
			through.Reset()
			m.line(marked)
		}
		if c == '\n' {
			m.pass = false
		}
	}
	if _, err := m.out.Write(through.Bytes()); err != nil {
		return 0, err //nolint:wrapcheck // the terminal's own error
	}
	return len(p), nil
}

// hold adds byte c to the held start of a line, and decides on it: an empty
// line is dropped, a whole marked line is given back, and a line that cannot
// be marked, or ends without being, is passed through.
func (m *markedLines) hold(c byte, through *bytes.Buffer) string {
	m.held = append(m.held, c)
	text := strings.TrimRight(string(m.held), "\r\n")
	word, _ := core.UnlinkWord(text)
	switch {
	case c == '\n' && text == "":
		m.held = nil
	case c == '\n' && word != "":
		marked := string(m.held)
		m.held = nil
		return marked
	case c == '\n' || !core.UnlinkMarked([]byte(text)):
		through.Write(m.held)
		m.held, m.pass = nil, c != '\n'
	}
	return ""
}

// flush passes on a line held at the end of the output, which was not one
// the script marks after all.
func (m *markedLines) flush() {
	if len(m.held) > 0 {
		_, _ = m.out.Write(m.held) // the terminal is gone if this fails
		m.held = nil
	}
}
