package main

import (
	"context"
	"strings"
)

// maxStatusLines is how many tasks or changed files each part of the session
// start shows.
const maxStatusLines = 20

// sessionStart records the session's baseline and shows Claude the work: tasks
// in progress, tasks ready to start and uncommitted changes. A part that fails
// says so in its place, so the rest still reaches Claude.
func sessionStart(ctx context.Context, e *env) error {
	in, err := readHookInput(e)
	if err != nil {
		return err
	}
	if err := saveBaseline(ctx, e, in.SessionID); err != nil {
		e.out.line(msgNoBaseline(err))
	}
	e.out.line(msgSessionWork)
	taskLine := func(line string) bool { return strings.HasPrefix(line, " ") }
	showList(ctx, e, msgInProgress,
		backlogCommand("task", "list", "-s", "In Progress", "--plain"), taskLine)
	showList(ctx, e, msgReady,
		backlogCommand("task", "list", "-s", "To Do", "--ready", "--plain"), taskLine)
	showList(ctx, e, msgUncommitted,
		command{args: []string{"git", "status", "--short"}},
		func(line string) bool { return strings.TrimSpace(line) != "" })
	return nil
}

// backlogCommand runs the pinned Backlog.md through its script, with sh so it
// runs on Windows too.
func backlogCommand(args ...string) command {
	return command{args: append([]string{"sh", "scripts/backlog"}, args...)}
}

// showList prints a title and the lines of a program's output that keep says
// to show, indented under it.
func showList(ctx context.Context, e *env, title string, c command, keep func(string) bool) {
	e.out.line(title)
	out, err := e.r.run(ctx, c)
	if err != nil {
		e.out.line(msgProblem(err))
		return
	}
	var lines []string
	for line := range strings.Lines(string(out)) {
		if keep(line) {
			lines = append(lines, "  "+strings.TrimSpace(line))
		}
	}
	if len(lines) == 0 {
		e.out.line(msgNone)
		return
	}
	e.out.line(firstLines(strings.Join(lines, "\n"), maxStatusLines))
}
