---
status: accepted
date: 2026-12-18
---

# Pin Go and the tools in the repo, and write the checks and hooks in Go

## Context and Problem Statement

The owner wants tidy code with no duplication, enforced by tools, and tools installed in one deletable place. The melospeak setup uses shell hooks with jq, which is not installed on this PC, and lefthook. See `docs/research/go-toolchain.md` and `docs/research/claude-code-setup.md`.

## Considered Options

- Shell hooks, as in melospeak, or one Go program for checks and hooks, as vmkit does with its Python guard
- lefthook, or git's `core.hooksPath` with two short scripts
- Tools installed system-wide, or pinned in the repo

## Decision Outcome

Chosen: go.mod says `go 1.27.0` and `toolchain go1.27.5`, so Go downloads the newest release into its module cache. golangci-lint v2.16.0 is pinned alone in `tools/golangci-lint/go.mod`, and deadcode and govulncheck share `tools/go.mod`; the dev program builds them into the git-ignored `.tools/bin`. One program, `go run ./internal/dev`, runs verify, the coverage check and every hook, for Claude Code and for git. Git hooks are two short scripts in `.githooks`, enabled with `git config core.hooksPath .githooks`.

lefthook was rejected because, run through `go tool`, it let a failing commit through when it could not find itself (tested). Shell hooks were rejected because of jq and Windows quoting, and because hooks in Go can have unit tests.

### Consequences

- Good: one check program for every route, with tests; nothing installed outside the repo and Go's caches.
- Good: the lint configuration catches duplication (dupl at 50 tokens), long functions, deep nesting, and impure imports in `internal/core`.
- Bad: the race detector needs a C compiler on Windows. This PC has one; the dev program fails with a clear message where there is none.

## Update 2026-12-18

The purity rule in `.golangci.yml` also covers `internal/proto`, because the design makes the protocol pure too. The lint configuration also rejects `log` and `slog` output outside `internal/output`, and `runtime.GOOS` outside files named for an OS, and lets test files and `internal/testutil` exit and write to stdout for the fake editor (RD-1.1, after review).

## Update 2026-12-18, the dev program

`go run ./internal/dev verify` (RD-1.2) runs the race detector and coverage in one `go test` run instead of two, which saves a full test run. It checks the pins by comparing the three modules' go and toolchain lines with each other, and each tool module's tools with one table in the dev program, so no version number is written twice. deadcode findings count only when every system that compiles the function's file reports them. On macOS the race detector needs no C compiler, so the compiler check runs on Windows and Linux only. Programs' stderr is kept out of output that is parsed, and shown when a program fails.
