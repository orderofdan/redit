# redit

Edit files on Linux servers, and macOS and FreeBSD ones too (RD-52), in a text editor on your own computer. Inside an SSH session, `redit FILE` (or any program that runs redit as `EDITOR`, such as git, crontab or sudoedit) opens the file in the owner's local editor; pressing Enter in the SSH terminal writes the changes back, and cancelling leaves the file untouched. The owner is blind and uses NVDA on Windows, VoiceOver on macOS and LINDA on Linux (an unofficial port of NVDA to the Linux desktop); redit exists because nano is hard with a screen reader. Two Go programs: `redit` on the server, `redit-local` on the owner's computer (decision 0001). Design: `docs/DESIGN.md`. Status: the design was approved on 2026-12-18; M0 (foundation) and M1 (first edit) are done: redit, redit-local run, redit-local setup and redit-local editor exist and pass the end-to-end tests through a real sshd, redit falls back to a terminal editor when no redit-local answers, and on 2026-12-19 the owner edited their own file, a root-owned file through sudoedit, and files from git and crontab on a real server, from Windows with Notepad++ and NVDA. M2 (everyday editor, RD-3) was done on 2026-12-20: several files, the conflict check, line numbers, stale sockets, the right socket among several, sudo through SUDO_UID, git, crontab, visudo and systemctl edit as callers, callers' copies named by their real files, and redit-local doctor, each checked live on the owner's server with the owner's go-ahead. M3 (comfort, RD-4), started on 2026-12-20 with the owner's go-ahead, was done on 2026-12-22: wait mode, the system's default editor, the helper's log, notifications, starting at login on each system, `redit-local stop` and `redit-local ssh`, and, at the owner's later request, setup's offer of `StreamLocalBindUnlink` through sudo (RD-4.6, decision 0016). M4 (release, RD-5) was done on 2026-12-25 with 0.1.0, the first release, built by GitHub Actions from a tag, unsigned (decision 0015), and installed with one line from the install scripts each release publishes (decision 0018).

## Commands

- `scripts/backlog task list --plain` and `scripts/backlog task <id> --plain`: the work. The script runs the Backlog.md version pinned in `tools/backlog` and installs it there on first use; never install Backlog.md globally.
- `go run ./internal/dev verify`: modules, format, lint for every OS (Linux with the `e2e` build tag; FreeBSD for redit and its packages only, since only redit runs there), builds for every target, FreeBSD's for redit alone, tests with coverage, race detector, dead code, vulnerabilities; the last line is the verdict. Must pass before a task is done. `--fast` skips the race detector, dead code and vulnerabilities. Run it from the repo's root. It builds the pinned tools into `.tools/bin` when they are missing or the tool modules changed.
- `go run ./internal/dev setup`: enables the git hooks (`core.hooksPath`) and builds the pinned tools into `.tools/bin`. Run once per clone.
- `go run ./internal/dev dist`: builds `redit` for Linux, macOS and FreeBSD, each on x86_64 and arm64, into `internal/local/dist` (git-ignored), then `redit-local` into `dist/` with all six inside it, and removes the six again (decision 0009). `go run ./internal/dev dist darwin/arm64` builds `redit-local` for another system, as `dist/redit-local-darwin-arm64`; never set `GOOS` for it, which would build the dev program itself for that system. `go run ./internal/dev dist all` builds `redit-local` for the six release targets, Windows, macOS and Linux on x86_64 and arm64, as `dist/redit-local-OS-ARCH` (`.exe` on Windows), with `redit` built once and inside each, and writes `dist/SHA256SUMS` in the format `sha256sum -c` reads (RD-5.1). Any other build of `redit-local` has no `redit` to install.
- `go run ./internal/dev wsl`: runs every package's tests with the race detector in WSL, on Windows only, with the Go that go.mod names, fetched once into `.tools/wsl` (its build caches live in WSL's home, as Go's caches do), and with Ubuntu's sshd for the end-to-end tests, fetched once with `apt-get download` and unpacked into `.tools/wsl/openssh` without installing it. It always passes `-race -count=1`, then the arguments given, or `./...` when there are none, for example `go run ./internal/dev wsl -run TestX ./internal/remote`. Use it for Linux-only code before pushing.
- `go test ./cmd/redit-local -update`: writes the Windows manifest objects (`rsrc_windows_*.syso`) again after `cmd/redit-local/manifest.xml` changes; without `-update` the test fails when they differ.
- `go test ./internal/<pkg>/ -run <TestName>`: one test. `go test -fuzz <FuzzName> ./internal/proto/`: fuzz one target.
- Commits are checked fast (format and lint of what is staged); a push runs the full verify on the pushed commit, then fuzzes each fuzz target for 10 seconds, and takes a few minutes, so give it a long timeout. A push whose commits change only `docs/`, `backlog/`, or Markdown outside `internal/` and `cmd/`, the files CI ignores, skips both and takes seconds. A fuzz failure saves the failing input under the package's `testdata/fuzz`; commit it with the fix.
- Releases: pushing a tag `vX.Y.Z` runs `.github/workflows/release.yml`, which calls verify on the three systems, builds with `dist all`, checks the build says the tag's version, and publishes the six programs, `SHA256SUMS` and the install scripts `install/install.sh` and `install/install.ps1` (decision 0018) with the notes `go run ./internal/dev notes vX.Y.Z` takes from CHANGELOG.md's `## [X.Y.Z]` section, which must exist first. Unsigned (decision 0015). Tag only with the owner's go-ahead.
- CI: GitHub Actions runs verify on Linux, Windows and macOS for pushes to main and pull requests (`.github/workflows/verify.yml`), with the end-to-end tests against the runner's own sshd on Linux and macOS (RD-57), and the tests of redit's packages on FreeBSD 14.3 in a virtual machine (vmactions/freebsd-vm), as an ordinary user so the permission tests run (RD-55), since redit runs on FreeBSD servers and GitHub has no FreeBSD runner (RD-52.3), except when a push or pull request only changes `docs/`, `backlog/`, or Markdown outside `internal/` and `cmd/`; `ciPaths` in `internal/dev/stop.go` is that list, and a test keeps the workflow equal to it. `gh run list` and `gh run watch` show the result; check it after each push, because the pre-push hook runs on this PC's system only. Dependabot opens one pull request a week when a pinned action has a release at least a week old (`.github/dependabot.yml`); merge it once CI passes, then pull. The repo is public at github.com/orderofdan/redit.
- Pushes to main are allowed without asking (owner, 2026-12-19). The GitHub ruleset `main` (owner, 2026-12-25) lets others change main only through pull requests that are up to date with it and pass the four CI checks, merged by squash or rebase, and forbids force-pushes and deleting it; the repository's admins bypass it, so this session's pushes, made with the owner's login, still go straight to main. A pull request that changes only docs runs no CI, so its required checks never report and the owner merges it with the bypass. The pre-push hook runs the full verify on what is pushed, unless only docs changed, and CI runs it again on GitHub.

## Workflow

- Work is tracked in Backlog.md. Use the CLI with `--plain`; never change files in `backlog/` directly except `backlog/config.yml` (the guard blocks the rest).
  - Start: `scripts/backlog task edit <id> -s "In Progress" -a @claude --plan "<steps>"`.
  - Large tasks: break them into subtasks before coding (`scripts/backlog task create "<title>" -p <id> --ac "<criterion>"`).
  - While working: `--append-notes` with decisions, surprises and what was tested.
  - Finish: the `/finish-task <id>` skill.
- Update the task whenever you change code. The Stop hook blocks the turn if code changed and no task did, or if go build or go vet fails.
- New work found mid-task: create a task or draft; do not widen the current task.
- One task at a time. Small commits with Conventional Commits messages that name the task ID (`feat(proto): ... (RD-2)`).
- Ask the owner one question at a time, with the question tool. Don't build ahead of the backlog without the owner's go-ahead.

## Docs never go stale

Every change updates every doc it affects, in the same task and the same commit: README, this file, `.claude/rules/`, `docs/DESIGN.md`, `docs/SETTINGS.md`, SECURITY.md, decision records (a dated Update section, never a silent rewrite), command help and messages, and CHANGELOG.md for anything users notice. The task notes name what was updated, or say nothing was affected. A change is not done until its docs are.

## Rules that apply everywhere

- Tests are mandatory: every acceptance criterion and every package (`.claude/rules/tests.md`).
- `internal/core` and `internal/proto` are pure: no files, network, processes or OS path rules. The linter enforces it. Everything that can be decided without the system lives there and is tested directly (`.claude/rules/go.md`).
- No duplication. Before writing, search for an existing function or test helper. When logic, a message or test steps appear a second time, move them to the lowest package that fits. The linter catches copies of about ten lines; the reviewer catches smaller and reworded ones.
- Do not over-engineer: no abstraction with one caller, no unused options, no dead or commented-out code. Three clear lines beat a clever helper.
- Never write a server file the user did not apply, and never let a failure lose the user's edited copy (`.claude/rules/safety.md`).
- No new dependency without a reason in the task notes.
- Never skip git hooks or weaken a check to pass. Fix the cause.

## Research, don't guess

If unsure about OpenSSH, sudo, a program that calls an editor, an editor's command line, Go, a screen reader or a tool, use the `/research` skill. Findings go in `docs/research/<topic>.md` with dates, versions and sources. Check that folder and `docs/decisions/` first; fifteen research documents already cover SSH forwarding, editor callers, local editors, shell startup files, prior art, Go tooling, GitHub Actions, this Claude Code setup, login and notifications, private files on Windows, installing unsigned downloads, macOS and FreeBSD servers, flock's errors on file systems without locks, file identity on overlayfs, and the calls that act on an open file rather than its name.

## Writing style

- What redit and redit-local print: short, a status word first ("Opened", "Saved", "Cancelled", "Problem"), the file's name first in lists, the same wording every time. The one exception is a list to choose from: a Choose line, then each choice on its own line with its number first, such as "2, Notepad++.", so a screen reader says each on its own. Problems say what happened and what to do next, in one or two sentences.
- Docs, task notes, decision records, commit messages and the changelog: plain, complete sentences that say what changed and why. No compressed fragments.
- The application's name is Redit, capitalised, wherever it means the application as a proper noun: "Redit writes a file only when you apply", "Problem: Redit takes only file names". Lower case `redit` and `redit-local` are program and command names: what you type (`redit FILE`, `redit --version`, "run redit again", `redit-local setup`), a program as a file or an instance ("setup installs redit on the server", "the redit inside redit-local", "redit and redit-local" when the two programs are contrasted), and paths and identifiers (`~/.local/bin/redit`, `.redit`, `REDIT_FALLBACK`). Decision records and research documents keep their wording as written (owner, 2026-12-25, RD-113).
- Everywhere, including replies to the owner: no tables, no filler or marketing words, no praise, no hedging, no restating.

## Safety while developing

- Never connect to the owner's servers, change `~/.ssh/config`, or change any sshd configuration without the owner's OK each time. Tests use an unprivileged sshd on localhost with its own config in a temporary folder.
- Never run sudo on the owner's machines. Behaviour under sudo and sudoedit is tested in WSL on scratch files, without changing WSL's configuration.
- Tests never launch a real editor window: the owner is blind, and an unexpected window is disruptive. Tests use a fake editor program. A manual check with a real editor is listed in the task notes for the owner.
- Nothing is installed outside the repo, Go's caches and `.tools/`.
- The repo is public, so no personal details go into any file, task note, commit message or test: no names, email addresses, computer or server host names, user names (tests use `bob` or `alice`), home folder paths such as `C:\Users\NAME` or `/home/NAME`, key file names or LAN addresses. Write "the owner's server" or SERVER, and "this PC" or COMPUTER.

## Machines

- Windows 11 PC: development. Go 1.27 (the toolchain line fetches go1.27.5), Git Bash with OpenSSH 10.3p1, Windows OpenSSH 9.5p2, a per-user gcc for the race detector, the GitHub CLI 2.100.0, Notepad++ 8.9 and classic Notepad.
- WSL Ubuntu 24.04 on the same PC: Linux tests (`go run ./internal/dev wsl`), sudo and sudoedit behaviour, the end-to-end sshd tests. It has git, gcc, curl and the ssh client, but no Go of its own (the wsl command fetches one into `.tools`) and no sshd of its own (the wsl command unpacks Ubuntu's into `.tools/wsl/openssh`).
- The owner's Macs and Linux servers: manual tests, by the owner or with the owner's OK for each. A Claude Code session on the owner's Mac, reached with SendMessage over Remote Control, runs macOS checks from its own clone in the owner's desktop session; it ran verify, the Login Items check and a full edit from the owner's server on 2026-12-22 (macOS 26.7.3, Apple Silicon). Send it plans that list everything they write, and let it ask the owner.

## Where things are

- Design: `docs/DESIGN.md`. Protocol: `docs/PROTOCOL.md`. Decisions: `docs/decisions/` (MADR). Research: `docs/research/`. Settings: `docs/SETTINGS.md`. User-visible changes: `CHANGELOG.md` under Unreleased. What redit promises and how to report a security problem: `SECURITY.md`, kept true whenever a guarantee, a limit or the trust between servers and this computer changes; reports arrive through GitHub's private vulnerability reporting, turned on with the owner's go-ahead on 2026-12-24.
- Install scripts: `install/install.sh` and `install/install.ps1`, published with each release (decision 0018).
- For outside contributors: `CONTRIBUTING.md`, which points to this file and `.claude/rules/` rather than repeating them; keep it true when a rule, a check or the workflow changes.
- Review: the `code-reviewer` agent in `.claude/agents/`, run from `/finish-task`.
- The reference for this setup: the owner's melospeak and vmkit repos (`orderofdan` on GitHub).

## Gotchas

- Start Claude Code from this folder, or project agents, skills and hooks do not load.
- Lint for another OS by setting GOOS on the built linter binary only (`GOOS=linux .tools/bin/golangci-lint run ./...`). `GOOS=linux go tool golangci-lint` builds a Linux binary of the linter itself and fails.
- In PowerShell, quote `-modfile=...` arguments (`"-modfile=tools/go.mod"`), or PowerShell splits them at the dot.
- `go test -race` needs cgo and a C compiler on Windows and Linux; without one, Go turns cgo off and `-race` fails. verify checks for the compiler first. macOS needs none.
- deadcode exits 0 even when it finds dead code, and its result holds for one GOOS only; the dev program runs it per OS and checks the output.
- An untracked file that is not git-ignored marks builds `+dirty` and changes the stamped version; keep build output in git-ignored folders.
- Hook and script files must keep LF endings (`.gitattributes`) and be committed executable: `git update-index --chmod=+x FILE`.
- Claude Code's hooks run `.claude/hooks/guard`, which runs a built copy of the dev program in `.tools/bin` and rebuilds it when a file in `internal/dev` is newer. While the dev program does not build, the last copy keeps guarding. A guard that builds but fails on every call blocks every Bash, Edit and Write call; then ask the owner to set `"disableAllHooks": true` in `.claude/settings.local.json` (Claude Code reloads it at once), fix the guard, and remove the setting again. Claude Code applies a change to `.claude/settings.json` hooks at once, in the running session.
- The guard reads Bash and PowerShell commands word by word to find skipped hooks and writes into `backlog/`, with quoted text left out. It catches mistakes, not every way around it.
- `encoding/json/v2` words some of its errors differently from one process to the next, on purpose. Tests check `errors.Is` and redit's own text, never the library's wording.
- The end-to-end tests (`internal/local/e2e_unix_test.go`, on Linux and macOS) run the sshd that `REDIT_TEST_SSHD` names, and fail rather than skip for anything missing when it is set (CI and the wsl command set it); without it they use `/usr/sbin/sshd` or skip. They build `redit` with the `e2e` tag (`internal/remote/lookup_e2e.go`), which takes `HOME` instead of the user database, so the test sshd's `SetEnv HOME=` keeps redit out of the real home folder. verify lints Linux with the tag, so that file is linted there and the file it replaces is linted for Windows and macOS.
- Released sshd versions leave forwarded socket files behind; a test that reconnects with the same socket path fails unless its sshd config sets `StreamLocalBindUnlink yes`.
- Git on this PC has `core.autocrlf` set to true, and Python's text writes on Windows produce CRLF. `.gitattributes` keeps commits LF either way; when a script writes files, write LF (in Python, `newline=""` or `write_bytes`) so `git status` does not show files as changed after a commit.
