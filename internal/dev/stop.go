package main

import (
	"context"
	"path"
	"slices"
	"strings"
)

// stop keeps Claude working when the session changed code and no task, or when
// the Go code does not build or vet. When Claude is already continuing because
// of this hook, it lets Claude stop, so a problem Claude cannot fix does not
// hold the session.
func stop(ctx context.Context, e *env) error {
	in, err := readHookInput(e)
	if err != nil || in.StopHookActive {
		return err
	}
	touched, err := touchedFiles(ctx, e, in.SessionID)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(touched, isCode) && !slices.ContainsFunc(touched, isTask) {
		block(e, msgTaskNotUpdated)
		return nil
	}
	if !slices.ContainsFunc(touched, isGo) {
		return nil
	}
	for _, args := range [][]string{{"go", "build", "./..."}, {"go", "vet", "./..."}} {
		if _, err := e.r.run(ctx, command{args: args}); err != nil {
			blockWithOutput(e, msgFailed(strings.Join(args[:2], " ")), err)
			return nil
		}
	}
	return nil
}

// ciPaths are the files CI runs verify for, as paths in the workflow
// .github/workflows/verify.yml lists them, in order. That is everything but
// Markdown, docs/ and backlog/, and again everything in internal/ and cmd/,
// where a program can embed Markdown: the dist folder in internal/local needs
// its README.md. As in GitHub's filters, the last pattern that matches a file
// decides, and a pattern that starts with an exclamation mark excludes. The
// pattern "**" matches every file, "**X" every file ending in X, and "D/**"
// every file in D.
var ciPaths = []string{"**", "!**.md", "!docs/**", "!backlog/**", "internal/**", "cmd/**"}

// isCode says whether a changed file is code, settings or tooling, as opposed
// to tasks and docs: one CI runs verify for.
func isCode(name string) bool {
	code := false
	for _, pattern := range ciPaths {
		glob, exclude := strings.CutPrefix(pattern, "!")
		if end, ok := strings.CutPrefix(glob, "**"); ok && strings.HasSuffix(name, end) ||
			!ok && strings.HasPrefix(name, strings.TrimSuffix(glob, "**")) {
			code = !exclude
		}
	}
	return code
}

func isTask(name string) bool {
	return strings.HasPrefix(name, "backlog/") && name != "backlog/config.yml"
}

func isGo(name string) bool {
	base := path.Base(name)
	return strings.HasSuffix(base, ".go") || base == "go.mod" || base == "go.sum"
}
