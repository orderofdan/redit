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

// docsPaths are the files CI does not run verify for, as paths-ignore in
// .github/workflows/verify.yml lists them: Markdown anywhere, docs/ and
// backlog/. "**X" matches every file ending in X, and "D/**" every file in D.
var docsPaths = []string{"**.md", "docs/**", "backlog/**"}

// isCode says whether a changed file is code, settings or tooling, as opposed
// to tasks and docs. Markdown in internal/ and cmd/ is code, because a program
// can embed it: //go:embed dist needs internal/local/dist/README.md.
func isCode(name string) bool {
	if strings.HasPrefix(name, "internal/") || strings.HasPrefix(name, "cmd/") {
		return true
	}
	return !slices.ContainsFunc(docsPaths, func(pattern string) bool {
		if end, ok := strings.CutPrefix(pattern, "**"); ok {
			return strings.HasSuffix(name, end)
		}
		return strings.HasPrefix(name, strings.TrimSuffix(pattern, "**"))
	})
}

func isTask(name string) bool {
	return strings.HasPrefix(name, "backlog/") && name != "backlog/config.yml"
}

func isGo(name string) bool {
	base := path.Base(name)
	return strings.HasSuffix(base, ".go") || base == "go.mod" || base == "go.sum"
}
