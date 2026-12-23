package local

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// A Server runs a shell script on a server and gives what it printed. Setup
// reaches servers through it; tests run the script on this computer.
type Server interface {
	Run(ctx context.Context, script string) (string, error)
}

// SSH is a server reached with the system's ssh, as the user would log in, so
// the user's SSH config, keys and password prompts all apply. The script goes
// to sh -s on standard input, which works whatever the user's login shell is.
// What ssh says on standard error also goes to Errors, so a banner or a
// question reaches the user.
type SSH struct {
	Host    string
	Errors  io.Writer
	Program string // the ssh program; "ssh" when empty, and a fake in tests
}

// program is the ssh program to run.
func (s SSH) program() string {
	if s.Program == "" {
		return "ssh"
	}
	return s.Program
}

// sshQuiet turn off what setup's own connections must not do: bind the
// RemoteForward socket setup writes, which released sshd versions leave
// behind and which would then block the user's next login's forward; forward
// X11 or the user's agent; or run a RemoteCommand from the user's config,
// such as one that starts tmux, in place of setup's script.
var sshQuiet = []string{
	"-o",
	"ClearAllForwardings=yes",
	"-o",
	"ForwardX11=no",
	"-o",
	"ForwardAgent=no",
	"-o",
	"RemoteCommand=none",
}

// sshOptions are setup's connections' options: no terminal, and sshQuiet.
var sshOptions = append([]string{"-T"}, sshQuiet...)

// sshFresh make a connection that proves a new login works: its own, never
// one shared through ControlMaster, made before; asking nothing, since the
// terminal belongs to the root step meanwhile; and soon given up.
var sshFresh = []string{
	"-o",
	"ControlPath=none",
	"-o",
	"ControlMaster=no",
	"-o",
	"BatchMode=yes",
	"-o",
	"ConnectTimeout=10",
}

// sshWait is how long Run waits, after ssh ends, for anything ssh started,
// such as a ProxyCommand, that still holds its output.
const sshWait = 5 * time.Second

// An SSHError is ssh, or the script on the server, failing, with the last
// line it wrote to standard error.
type SSHError struct {
	Host     string
	NoSSH    bool // the ssh program was not found
	Install  bool // the install failed, rather than the probe
	ExitCode int  // 255 when ssh itself failed, before or during the connection
	Said     string
	Err      error
}

func (e *SSHError) Error() string { return fmt.Sprintf("ssh %s: %v: %s", e.Host, e.Err, e.Said) }

func (e *SSHError) Unwrap() error { return e.Err }

// sshFailed is ssh's own exit status for a connection it could not make or
// keep.
const sshFailed = 255

// Run runs the script on the server with ssh; the host has passed
// core.CheckHost and comes after --, so it cannot be taken as an option.
func (s SSH) Run(ctx context.Context, script string) (string, error) {
	return s.run(ctx, nil, script)
}

// Prove runs the script over a new connection of its own that asks nothing,
// as a new login after a change to sshd must (RD-4.6).
func (s SSH) Prove(ctx context.Context, script string) error {
	_, err := s.run(ctx, sshFresh, script)
	return err
}

// run runs the script with setup's options and extra ones.
func (s SSH) run(ctx context.Context, extra []string, script string) (string, error) {
	args := append(append(append([]string{}, sshOptions...), extra...), "--", s.Host, "sh -s")
	cmd := exec.CommandContext(ctx, s.program(), args...) //nolint:gosec // G204: as above.
	cmd.Stdin = strings.NewReader(script)
	cmd.WaitDelay = sshWait
	var out, errs bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errs
	if s.Errors != nil {
		cmd.Stderr = io.MultiWriter(&errs, s.Errors)
	}
	err := cmd.Run()
	switch {
	case err == nil:
		return out.String(), nil
	case ctx.Err() != nil:
		return "", fmt.Errorf("ssh %s: %w", s.Host, ctx.Err())
	case errors.Is(err, exec.ErrNotFound):
		return "", &SSHError{Host: s.Host, NoSSH: true, Err: err}
	}
	return "", &SSHError{
		Host:     s.Host,
		ExitCode: sshStatus(err),
		Said:     lastLine(errs.String()),
		Err:      err,
	}
}

// rootAllowed lets RunAsRoot run; TestMain turns it off, so no test can run
// a script as root on the machine running the tests.
var rootAllowed = true

// errRootOff is RunAsRoot in a test.
var errRootOff = errors.New("running as root is off in tests")

// RunAsRoot runs script as root on the server through sudo, with ssh -t and
// this terminal, so sudo asks for the password there if it needs one and
// redit-local never sees it; the server's output, which the terminal carries
// together, goes through markedLines (RD-4.6). As for redit-local ssh, a
// Ctrl+C reaches the server, whose script undoes what it did, so ssh is not
// tied to a context and can put the terminal back as it ends; ssh says
// nothing of its own but errors, and gives up on a server that stops
// answering for a minute.
func (s SSH) RunAsRoot(script string, out io.Writer, line func(string)) error {
	if !rootAllowed {
		return errRootOff
	}
	args := append(append([]string{
		"-t", "-o", "LogLevel=ERROR", "-o", "ServerAliveInterval=15",
		"-o", "ServerAliveCountMax=4",
	}, sshQuiet...),
		"--", s.Host, core.UnlinkCommand(script))
	//nolint:gosec,noctx // G204: as for Run, with redit's own script; ssh ends as the user ends it, not with ctx.
	cmd := exec.Command(s.program(), args...)
	lines := &markedLines{out: out, line: line}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, lines, s.Errors
	err := cmd.Run()
	lines.flush()
	if err == nil {
		return nil
	}
	return &SSHError{Host: s.Host, ExitCode: sshStatus(err), Err: err}
}

// sshStatus is the exit status of an ssh that failed, or sshFailed when it
// did not run to an exit, as when a signal ended it.
func sshStatus(err error) int {
	if code, ran := exitStatus(err); ran {
		return code
	}
	return sshFailed
}

// lastLine is the last line of text that is not empty.
func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// What a server can be that setup will not install on, or what changed
// between looking and installing.
var (
	ErrReditDirLink = errors.New("~/.redit on the server is a link")
	ErrChanged      = errors.New("a file on the server changed since setup looked")
	ErrNotInstalled = errors.New("the files on the server do not match what was sent")
)

// A SystemError is a server running a system redit does not run on, as
// uname -s names it (RD-52).
type SystemError struct {
	System string
}

func (e *SystemError) Error() string { return "the server runs " + e.System }

// serverSystemOK says whether redit runs on a server's system, as uname -s
// names it.
func serverSystemOK(system string) bool {
	_, ok := core.ServerSystem(system)
	return ok
}

// An UnreadableError is a key or redit on the server that is there but
// cannot be read, or is not a file, so setup can neither check nor replace it.
type UnreadableError struct {
	File string // as the user would write it, such as ~/.local/bin/redit
}

func (e *UnreadableError) Error() string { return e.File + " on the server cannot be read" }

// A MissingToolsError is a server without commands setup needs.
type MissingToolsError struct {
	Tools []string
}

func (e *MissingToolsError) Error() string { return "the server lacks " + strings.Join(e.Tools, ", ") }

// ProbeServer learns what setup needs to know about the server, and refuses
// one setup cannot install on.
func ProbeServer(ctx context.Context, srv Server, name string) (core.Probe, error) {
	script, err := core.ProbeScript(name)
	if err != nil {
		return core.Probe{}, err
	}
	answer, err := srv.Run(ctx, script)
	if err != nil {
		return core.Probe{}, err
	}
	p, err := core.ParseProbe(answer)
	switch {
	case err != nil:
		return core.Probe{}, err
	case !serverSystemOK(p.System):
		return p, &SystemError{System: p.System}
	case len(p.Missing) > 0:
		return p, &MissingToolsError{Tools: p.Missing}
	case p.ReditDir == core.DirLink:
		return p, ErrReditDirLink
	case p.KeySum == core.SumUnreadable:
		return p, &UnreadableError{File: "~/" + core.ServerKey(name)}
	case p.ReditSum == core.SumUnreadable:
		return p, &UnreadableError{File: "~/.local/bin/redit"}
	}
	return p, nil
}

// InstallOnServer makes the agreed changes, then checks by checksum that the
// server holds exactly what was sent.
func InstallOnServer(ctx context.Context, srv Server, in core.Install) error {
	script, err := core.InstallScript(in)
	if err != nil {
		return err
	}
	answer, err := srv.Run(ctx, script)
	if sshErr, ok := errors.AsType[*SSHError](err); ok {
		switch sshErr.ExitCode {
		case core.ChangedSinceProbe:
			return ErrChanged
		case core.NotFolder:
			return ErrReditDirLink
		case core.StartupKept:
			if in.Startup != nil {
				return &StartupKeptError{File: in.Startup.File, Copy: keptCopy(sshErr.Said)}
			}
		}
		sshErr.Install = true
	}
	if err != nil {
		return err
	}
	p, err := core.ParseProbe(answer)
	if err != nil {
		return err
	}
	if in.Key != nil && p.KeySum != core.Sum(in.Key) ||
		in.Redit != nil && p.ReditSum != core.Sum(in.Redit) ||
		in.Startup != nil && p.Startup[in.Startup.File].Sum != core.Sum(in.Startup.Text) {
		return ErrNotInstalled
	}
	return nil
}

// A StartupKeptError is a startup file the install script could not finish
// writing nor put back: File, relative to home, may be incomplete, and Copy
// on the server holds its old text.
type StartupKeptError struct {
	File, Copy string
}

func (e *StartupKeptError) Error() string {
	return "~/" + e.File + " may be incomplete; its old text is kept in " + e.Copy
}

// keptCopy finds the path of the kept old text in the last line the install
// script said, or "" when that line is not the one that names it.
func keptCopy(said string) string {
	kept, found := strings.CutPrefix(said, core.KeptMarker)
	if !found {
		return ""
	}
	return kept
}

// sshSaid is the last line ssh said for an SSHError, or "".
func sshSaid(err error) string {
	if sshErr, ok := errors.AsType[*SSHError](err); ok {
		return sshErr.Said
	}
	return ""
}

// ServerProblem is the line for a probe or an install that failed on host,
// or was stopped.
func ServerProblem(host string, err error) string {
	if sshErr, ok := errors.AsType[*SSHError](err); ok {
		return sshErr.problem(host)
	}
	if missing, ok := errors.AsType[*MissingToolsError](err); ok {
		return output.ServerMissingTools(host, missing.Tools)
	}
	if unreadable, ok := errors.AsType[*UnreadableError](err); ok {
		return output.ServerFileUnreadable(host, unreadable.File)
	}
	if kept, ok := errors.AsType[*StartupKeptError](err); ok {
		return output.StartupNotRestored(host, kept.File, kept.Copy)
	}
	if system, ok := errors.AsType[*SystemError](err); ok {
		return output.ServerNotSupported(host, system.System)
	}
	switch {
	case errors.Is(err, context.Canceled):
		return output.SetupCancelled(host)
	case errors.Is(err, ErrReditDirLink):
		return output.ReditDirLink(host)
	case errors.Is(err, ErrChanged):
		return output.ServerChanged(host)
	case errors.Is(err, ErrNotInstalled):
		return output.ServerNotInstalled(host)
	case errors.Is(err, core.ErrProbe):
		return output.ServerAnswerUnreadable(host)
	default:
		return output.SetupFailed(host, err)
	}
}

// problem is the line for ssh, or setup's script, failing.
func (e *SSHError) problem(host string) string {
	switch {
	case e.NoSSH:
		return output.NoSSH()
	case e.ExitCode == sshFailed:
		return output.SSHFailed(host, e.Said)
	case e.Install:
		return output.ServerScriptFailed(host, e.Said)
	default:
		return output.ServerProbeFailed(host, e.Said)
	}
}
