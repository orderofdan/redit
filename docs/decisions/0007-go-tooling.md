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

## Update 2026-12-18, the guard

The hooks (RD-1.3) are subcommands of the dev program: `guard pre-tool`, `guard post-edit`, `guard session-start` and `guard stop` for Claude Code, and `guard pre-commit` and `guard pre-push` for git. The research suggested options such as `guard --pre-commit`; subcommands match `verify` and `setup`.

Git's hooks run `go run ./internal/dev guard ...`, so a commit is always checked by the current code. Claude Code's hooks do not, because PreToolUse fails closed: while Claude is part way through editing the dev program and it does not compile, `go run` would fail and every later tool call, including the edit that fixes it, would be blocked. This happened once while the hooks were being added. So `.claude/hooks/guard` runs a built copy in `.tools/bin` and rebuilds it when a file in `internal/dev` is newer than the copy; when the build fails, the last copy keeps guarding, and the stop hook's `go build` check reports the failure. A built copy also starts in milliseconds instead of the half second `go run` takes. The copy only helps when the dev program does not compile: a guard that compiles but fails on every input is rebuilt and blocks every tool call, and the owner then turns the hooks off (CLAUDE.md, Gotchas). When the wrapper has no copy at all, it exits 2 for pre-tool, which blocks the tool call, and 1 for the other hooks, so that a guard that cannot run does not hold a Stop.

The pre-push hook runs verify in a temporary worktree of the pushed commit. Building the pinned tools there takes about 6 seconds with Go's build cache warm (measured on this PC), so the worktree builds its own `.tools` rather than sharing the working folder's.

## Update 2026-12-19, CI

GitHub Actions runs the same `go run ./internal/dev verify` on ubuntu-latest, windows-latest and macos-latest (RD-1.4), so CI checks exactly what a developer and the pre-push hook check, with no separate CI script. The actions are pinned to commits, and commits that only change Markdown, `docs/` or `backlog/` do not start a run. Details are in `docs/research/github-actions.md`.

## Update 2026-12-19, fuzzing before a push

The pre-push hook fuzzes each fuzz target of the pushed commit for 10 seconds after verify passes (RD-1.5). It finds the targets with `go test -list '^Fuzz' ./...`, so a new target is fuzzed without a change to the hook. A failing input, which go test writes into the temporary worktree, is copied to the same place in the working folder, so it can be committed with the fix and run as a seed in every test run.

## Update 2026-12-19, tests in WSL

`go run ./internal/dev wsl` runs the tests in WSL on Windows (RD-1.6), because WSL Ubuntu has no Go and Linux-only code would otherwise be tested only by CI after a push. The script `scripts/wsl-test` fetches the Linux release of the Go that go.mod's toolchain line names from dl.google.com into `.tools/wsl`, checks it against the published SHA-256, and runs `go test` with `GOTOOLCHAIN=local`. The checksum comes from the same server over HTTPS, so it catches a broken or cut-off download, not a compromised server; Go's own toolchain switching, which checks the checksum database, is not available before a Go exists in WSL. wsl.exe is called with `--exec`, because without it WSL passes the command line through a shell that splits it again. The first run took about two minutes, mostly the download; later runs about 17 seconds.

## Update 2026-12-19, sshd for the end-to-end tests

`scripts/wsl-test` also brings an sshd for the end-to-end tests (RD-2.6), because WSL Ubuntu has none and nothing may be installed outside the repo. It fetches Ubuntu's openssh-server package, and libwrap0, which that sshd needs, with `apt-get download`, which needs no root and checks the packages against apt's signed package lists. It unpacks them with `dpkg -x` into `.tools/wsl/openssh`, writes a small wrapper there that runs that sshd with its library, and sets `REDIT_TEST_SSHD` to the wrapper for `go test`. When apt-get cannot fetch the packages, usually because WSL's package lists are out of date, the command stops with a problem that says to run `sudo apt-get update` in WSL, rather than running the tests without the end-to-end ones. CI sets `REDIT_TEST_SSHD` to the Linux runner's `/usr/sbin/sshd`. verify lints Linux with the `e2e` build tag, which only the end-to-end tests' build of redit uses.

## Update 2026-12-19, docs-only pushes

The pre-push hook no longer runs verify and fuzzing for a pushed commit that changes only Markdown, `docs/` or `backlog/` compared with the remote's commit (RD-12). Checking such a push took several minutes, the same as a code change, while CI already skips it. The hook and the Stop hook share one list of those patterns, `docsPaths`, and a test keeps it equal to `paths-ignore` in `.github/workflows/verify.yml`.

The hook lists the changed files with `git diff-tree -r --name-only --no-renames`. Porcelain `git diff --name-only` detects renames by default and lists only the new name, so a Go file moved into `docs/` looked like a docs change; checked with git 2.55.0.windows.3 on this PC. Markdown under `internal/` and `cmd/` counts as code, because a program can embed it: `//go:embed dist` in `internal/local` needs `internal/local/dist/README.md`. CI's `paths-ignore` has no such exception, so the hook checks a little more than CI does. A commit is checked when any ref that pushes it needs checking, and a new branch, which has no remote commit to compare with, and any comparison git cannot make, still run the full checks. The one test that reads Markdown, the license check in `internal/dev`, then runs at the next code push, as it does in CI.

## Update 2026-12-19, Markdown that a program embeds

CI now runs verify when a push or pull request changes Markdown under `internal/` or `cmd/` (RD-13). Before, its `paths-ignore` skipped every Markdown file, including `internal/local/dist/README.md`, which `//go:embed dist` needs, so deleting it would have broken the build with no CI run. `paths-ignore` cannot make exceptions, so the workflow uses `paths` instead, with `!` patterns: everything, then not Markdown, `docs/` or `backlog/`, then again everything in `internal/` and `cmd/`. GitHub lets the last matching pattern decide. The list is `ciPaths` in `internal/dev/stop.go`, which replaces `docsPaths`; `isCode` evaluates it the same way for the pre-push hook and the Stop hook, and a test keeps the workflow's two lists equal to it, so the hooks and CI agree again.

## Update 2026-12-21, keeping the pins current

The actions stay pinned to commits, and Dependabot now proposes new pins: once a week it opens one pull request for every action with a newer release, which CI checks and the owner or Claude merges (RD-25, `.github/dependabot.yml`). Before, nothing updated them. The details are in `docs/research/github-actions.md`.

## Update 2026-12-22, a cooldown

Dependabot now proposes an action's release only once it is seven days old (`cooldown`, `default-days: 7`), so a release that turns out bad has time to be found and pulled before it reaches main (RD-32). A cooldown never delays a security update.

## Update 2026-12-23, the end-to-end tests on macOS

CI now sets `REDIT_TEST_SSHD` to `/usr/sbin/sshd` on the macOS runner as well as the Linux one, so the end-to-end tests run against Apple's sshd there and fail rather than skip when it or a caller is missing (RD-57). Their sshd folder and the server's home are made under `/tmp`, since macOS allows a socket's path only 103 bytes.
