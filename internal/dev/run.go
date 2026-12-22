package main

import (
	"context"
	"flag"
	"io"
	"time"
)

// env is what the dev program's commands share: the runner for programs, the
// input a hook reads, the reports for what is printed, and the clock.
type env struct {
	r      runner
	in     io.Reader
	out    *report
	errOut *report
	now    func() time.Time
}

func newEnv(in io.Reader, out, errOut io.Writer, r runner) *env {
	return &env{r: r, in: in, out: &report{w: out}, errOut: &report{w: errOut}, now: time.Now}
}

// run carries out one dev command and returns the process's exit status: 0 when
// it succeeded and 1 otherwise, including when its output could not be written.
func run(ctx context.Context, args []string, e *env) int {
	ok := false
	switch {
	case len(args) == 0:
		e.out.line(msgUsage)
	case args[0] == "verify":
		ok = runVerify(ctx, args[1:], e)
	case args[0] == "setup" && len(args) == 1:
		ok = setup(ctx, e)
	case args[0] == "dist":
		ok = runDist(ctx, args[1:], e)
	case args[0] == "wsl":
		ok = runWSL(ctx, args[1:], e)
	case args[0] == "notes":
		ok = runNotes(args[1:], e, changelogFile)
	case args[0] == "guard" && len(args) == 2:
		ok = guard(ctx, args[1], e)
	default:
		e.out.line(msgUsage)
	}
	if !ok || e.out.err != nil || e.errOut.err != nil {
		return 1
	}
	return 0
}

func runVerify(ctx context.Context, args []string, e *env) bool {
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	fast := flags.Bool("fast", false, "")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		e.out.line(msgUsage)
		return false
	}
	return verify(ctx, e, *fast)
}

// sayFailed says that a check failed, then what it printed.
func sayFailed(e *env, check string, err error) {
	e.out.line(msgFailed(check))
	e.out.line(err.Error())
}

// report writes lines and keeps the first write error, so callers need not check
// each line; run reports it through the exit status.
type report struct {
	w   io.Writer
	err error
}

func (r *report) line(s string) {
	if r.err == nil {
		_, r.err = io.WriteString(r.w, s+"\n")
	}
}
