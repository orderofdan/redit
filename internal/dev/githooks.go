package main

import (
	"bufio"
	"context"
	"os"
	"path"
	"slices"
	"strings"
)

// hooksDir holds git's hooks; setup points core.hooksPath at it.
const hooksDir = ".githooks"

// setup enables the git hooks and builds the pinned tools: what a fresh clone
// needs once.
func setup(ctx context.Context, e *env) bool {
	if _, err := e.r.run(
		ctx,
		command{args: []string{"git", "config", "core.hooksPath", hooksDir}},
	); err != nil {
		sayFailed(e, "enabling the git hooks", err)
		return false
	}
	e.out.line(msgHooksEnabled)
	if err := ensureTools(ctx, e); err != nil {
		sayFailed(e, "building the pinned tools", err)
		return false
	}
	e.out.line(msgPassed("pinned tools"))
	return true
}

// preCommit refuses a commit that stages a secrets file, or Go files that are
// badly formatted or fail lint. It checks the files as they are in the working
// folder, which is what is staged unless only part of a file was added.
func preCommit(ctx context.Context, e *env) error {
	out, err := e.r.run(ctx, command{
		args: []string{"git", "diff", "--cached", "--name-only", "--diff-filter=ACMR", "-z"},
	})
	if err != nil {
		return err
	}
	staged := strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })
	if secrets := slices.DeleteFunc(slices.Clone(staged), notSecret); len(secrets) > 0 {
		e.out.line(msgSecretsStaged(secrets))
		return errRefused
	}
	var goFiles, pkgs []string
	for _, name := range staged {
		if _, ok := repoGoFile(".", name); ok {
			goFiles = append(goFiles, name)
			if pkg := pkgPattern(name); !slices.Contains(pkgs, pkg) {
				pkgs = append(pkgs, pkg)
			}
		}
	}
	if len(goFiles) == 0 {
		return nil
	}
	if err := ensureTools(ctx, e); err != nil {
		return err
	}
	for _, c := range []check{
		{"formatting of the staged Go files", runTool(lintTool, append([]string{"fmt", "--diff"}, goFiles...)...)},
		{"lint of their packages", runTool(lintTool, append([]string{"run"}, pkgs...)...)},
	} {
		if err := c.do(ctx, e); err != nil {
			return refuse(e, c.name, err)
		}
	}
	return nil
}

// refuse says which check failed and what it printed, for a git hook.
func refuse(e *env, check string, err error) error {
	sayFailed(e, check, err)
	return errRefused
}

// notSecret says whether a staged file is not one that may hold secrets: keys,
// environment files and Claude Code's local settings. Templates such as
// .env.example hold no secrets.
func notSecret(name string) bool {
	base := strings.ToLower(path.Base(name))
	switch {
	case base == ".env.example", base == ".env.sample":
		return true
	case base == ".env", strings.HasPrefix(base, ".env."), strings.HasSuffix(base, ".secrets.env"),
		base == "claude.local.md", base == "settings.local.json",
		base == "id_rsa", base == "id_ecdsa", base == "id_ed25519":
		return false
	}
	return !slices.Contains([]string{".pem", ".key", ".p12", ".pfx"}, path.Ext(base))
}

// prePush runs verify, then short fuzzing, on each commit being pushed, in a
// temporary worktree of its own, so unfinished work in the working folder does
// not count.
func prePush(ctx context.Context, e *env) error {
	var commits []string
	lines := bufio.NewScanner(e.in)
	for lines.Scan() {
		// Each line is: local ref, local commit, remote ref, remote commit.
		fields := strings.Fields(lines.Text())
		// A ref being deleted has a local commit of all zeros.
		if len(fields) == 4 && strings.Trim(fields[1], "0") != "" &&
			!slices.Contains(commits, fields[1]) {
			commits = append(commits, fields[1])
		}
	}
	if err := lines.Err(); err != nil {
		return errReading("git's list of pushed refs", err)
	}
	for _, commit := range commits {
		if err := verifyCommit(ctx, e, commit); err != nil {
			return err
		}
	}
	return nil
}

func verifyCommit(ctx context.Context, e *env, commit string) error {
	dir, err := os.MkdirTemp("", "redit-push-")
	if err != nil {
		return errWriting("a temporary folder", err)
	}
	defer os.RemoveAll(dir) //nolint:errcheck // a leftover temporary folder is harmless.
	add := []string{"git", "worktree", "add", "--quiet", "--detach", dir, commit}
	if _, err = e.r.run(ctx, command{args: add}); err != nil {
		return err
	}
	defer e.r.run(context.WithoutCancel(ctx), command{ //nolint:errcheck // as above.
		args: []string{"git", "worktree", "remove", "--force", dir},
	})
	short := commit[:min(len(commit), 7)]
	e.out.line(msgVerifyingCommit(short))
	out, err := e.r.run(
		ctx,
		command{args: []string{"go", "run", "./internal/dev", "verify"}, dir: dir},
	)
	if err != nil {
		return refuse(e, "verify of commit "+short, err)
	}
	e.out.line(strings.TrimSpace(string(out)))
	return fuzzCommit(ctx, e, dir)
}
