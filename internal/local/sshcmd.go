package local

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os/exec"
	"path"
	"runtime"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// RunSSH is redit-local ssh [ssh options] HOST [command]: ssh with a socket
// of its own for this connection (SSHRun).
func RunSSH(ctx context.Context, args []string, in io.Reader, out, errs io.Writer) int {
	split, err := core.SplitSSHArgs(args)
	switch {
	case errors.Is(err, core.ErrOwnTag):
		return sayProblem(errs, output.SSHOwnTag())
	case errors.Is(err, core.ErrNotConnecting):
		return sayProblem(errs, output.SSHNotConnecting())
	case err != nil:
		return sayProblem(errs, output.SSHUsage())
	}
	r := SSHRun{
		Args: split, Name: computerName(), Program: "ssh", Versions: SSHVersionsWithSSH,
		In: in, Out: out, Errors: errs,
	}
	return r.Run(ctx)
}

// An SSHRun connects with ssh as the user asked, with a socket of its own for
// the connection, redit-NAME.ID.sock beside setup's, so a socket an earlier
// connection left behind never stops the forward (RD-4.5). The tag given
// with ssh -P makes ssh skip setup's own forward, which setup writes in the
// Match form for that (decision 0014).
type SSHRun struct {
	Args        core.SSHArgs
	Name        string                                      // this computer's name, from core.ComputerName
	Program     string                                      // ssh; tests give another
	Versions    func(ctx context.Context) ([]string, error) // what each ssh here says to -V, as for Setup
	In          io.Reader
	Out, Errors io.Writer
}

// Run checks that every ssh here knows tags, as setup does before it writes
// the Match form, and that setup's lines for the host are of that form, then
// runs ssh on the same terminal and gives its exit status. A stop during the
// checks, such as Ctrl+C, ends it without a word.
func (r SSHRun) Run(ctx context.Context) int {
	versions, err := r.Versions(ctx)
	switch {
	case ctx.Err() != nil:
		return exitFailed
	case err != nil && !isExit(err):
		return sayProblem(r.Errors, output.SSHNotStarted(err))
	case !tagsWork(ctx, func(context.Context) ([]string, error) { return versions, err }):
		return sayProblem(r.Errors, output.SSHTooOld())
	}
	fixed, problem := r.setupForward(ctx)
	switch {
	case ctx.Err() != nil:
		return exitFailed
	case problem != "":
		return sayProblem(r.Errors, problem)
	}
	forward, err := core.ConnectionForward(
		path.Dir(fixed.Socket),
		r.Name,
		randomID(),
		fixed.Port,
	)
	if err != nil {
		return sayProblem(r.Errors, output.SocketPathTooLong(r.Args.Host, path.Dir(fixed.Socket)))
	}
	return r.connect(forward)
}

// tagged is the user's options with the tag in front, since ssh keeps the
// first tag it is given, so a Tag of the user's own cannot replace it
// (checked with OpenSSH 10.3p1 and 9.5p2).
func (r SSHRun) tagged() []string {
	return append([]string{"-P", core.SSHTag}, r.Args.Options...)
}

// setupForward is setup's forward of this computer's socket for the host,
// as ssh -G reads the config with the user's options, which ssh -P
// redit-local-ssh must not make; otherwise the problem line.
func (r SSHRun) setupForward(ctx context.Context) (core.Forward, string) {
	plain, err := resolveSSH(ctx, r.Program, r.Args.Host, r.Args.Options)
	if err != nil {
		return core.Forward{}, output.ResolveFailed(r.Args.Host, sshSaid(err))
	}
	fixed, ok := forwardFor(plain, r.Name)
	if !ok {
		return core.Forward{}, output.SSHNotSetUp(r.Args.Host)
	}
	tagged, err := resolveSSH(ctx, r.Program, r.Args.Host, r.tagged())
	if err != nil {
		return core.Forward{}, output.ResolveFailed(r.Args.Host, sshSaid(err))
	}
	if _, still := forwardFor(tagged, r.Name); still {
		return core.Forward{}, output.SSHOldLines(r.Args.Host)
	}
	return fixed, ""
}

// connect runs ssh with the tag, the user's options and the connection's
// forward, then -- and the host, so ssh reads nothing after it as an option,
// and the command, on redit-local's own terminal. A Ctrl+C there reaches ssh
// too, which decides what it means, so ssh is not tied to ctx and redit-local
// waits for it. The exit status of ssh is passed on, as from ssh itself
// (decision 0004 is about redit); an ssh ended by a signal gives 255, as ssh
// does for its own failures.
func (r SSHRun) connect(forward string) int {
	args := append(r.tagged(), "-R", forward, "--", r.Args.Host)
	//nolint:gosec,noctx // G204: the user's own ssh arguments; ssh ends as the user ends it, not with ctx.
	cmd := exec.Command(r.Program, append(args, r.Args.Command...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = r.In, r.Out, r.Errors
	// Linux ties ssh to the thread that starts it (tieToUs).
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	started := tieToUs(cmd)
	err := cmd.Start()
	if err == nil {
		started(cmd.Process)
		err = cmd.Wait()
	}
	if status, ok := exitStatus(err); ok {
		return status
	}
	if err != nil {
		return sayProblem(r.Errors, output.SSHNotStarted(err))
	}
	return exitOK
}

// exitStatus is the exit status of a program that ran and failed, 255 for
// one a signal ended, and whether it ran.
func exitStatus(err error) (int, bool) {
	exitErr, ok := errors.AsType[*exec.ExitError](err)
	if !ok {
		return 0, false
	}
	if code := exitErr.ExitCode(); code >= 0 {
		return code, true
	}
	return sshFailed, true
}

// isExit says whether err is a program that ran and failed, rather than one
// that could not start.
func isExit(err error) bool {
	_, ok := exitStatus(err)
	return ok
}

// forwardFor is the forward of this computer's socket, redit-NAME.sock, in
// what ssh -G printed.
func forwardFor(resolved, name string) (core.Forward, bool) {
	for _, f := range core.Forwards(resolved) {
		if path.Base(f.Socket) == core.SocketFile(name) {
			return f, true
		}
	}
	return core.Forward{}, false
}

// randomID is 16 new random hexadecimal digits: one connection's socket's
// ID, or the nonce of setup's root step.
func randomID() string {
	id := make([]byte, 8)
	_, _ = rand.Read(id) // crypto/rand.Read never fails
	return hex.EncodeToString(id)
}
