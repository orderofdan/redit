package main

import (
	"context"
	"flag"
	"io"
	"time"
)

// env is what the dev program's commands share: the runner for programs, the
// report for what is printed, and the clock.
type env struct {
	r   runner
	out *report
	now func() time.Time
}

func newEnv(w io.Writer, r runner) *env {
	return &env{r: r, out: &report{w: w}, now: time.Now}
}

// run carries out one dev command and returns the process's exit status: 0 when
// it succeeded and 1 otherwise, including when its output could not be written.
func run(ctx context.Context, args []string, e *env) int {
	if len(args) == 0 || args[0] != "verify" {
		e.out.line(msgUsage)
		return 1
	}
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	fast := flags.Bool("fast", false, "")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 {
		e.out.line(msgUsage)
		return 1
	}
	if !verify(ctx, e, *fast) || e.out.err != nil {
		return 1
	}
	return 0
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
