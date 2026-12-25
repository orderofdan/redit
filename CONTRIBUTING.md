# Contributing to redit

Pull requests are welcome. redit is made for screen reader users, and its owner is blind and reviews every change with NVDA, so every pull request must follow the repo's existing style and pass the same checks the repo's own hooks and rules enforce.

## Reporting a problem

- Security problems: report them privately, as [SECURITY.md](SECURITY.md) says, never in a public issue.
- Bugs: open an issue with what you did, what happened and what you expected, and the output of `redit-local version`, `redit --version` on the server, and `redit-local doctor HOST`. Remove host names, user names, home folder paths and addresses from anything you paste.
- How redit sounds: if a line is hard to follow with your screen reader, say which line, which screen reader and what you heard. These reports are as welcome as bug reports.

## Before you start

- For a new feature or a change in behaviour, please open an issue first, so no one spends time on a change that will not be taken. Fixes for clear bugs, tests and doc corrections can go straight to a pull request.
- Read the parts of [CLAUDE.md](CLAUDE.md) that apply to everyone: "Commands", "Rules that apply everywhere", "Docs never go stale", "Writing style", "Gotchas", and the line on personal details under "Safety while developing". The rest of that file guides the project's own Claude Code agent and its task tracker.
- Read the rule files in [.claude/rules](.claude/rules): `go.md` for code, `tests.md` for tests, `safety.md` for anything that reads, writes or removes files, talks over the socket, or runs as another user, and `docs.md` for docs. [docs/DESIGN.md](docs/DESIGN.md) says how redit works and why, and [docs/decisions](docs/decisions) records each choice with its reasons; a change that goes against a decision needs an issue first.
- You do not need a task in `backlog/`, the project's own tracker; do not change files there. Name the issue your pull request fixes instead.

## Setting up

You need Go 1.27 or later (the module fetches the exact version it needs by itself), Git, and on Windows and Linux a C compiler such as gcc, which the race detector needs; macOS needs none. After cloning, run this once from the repo's root:

```
go run ./internal/dev setup
```

It turns on the repo's git hooks and builds the pinned tools into `.tools/`. The hooks are required: the commit hook checks the format and lint of what you commit and refuses files that hold secrets, such as `.env` files and private keys, and the push hook runs the full checks, then fuzzes each fuzz target for 10 seconds, which takes a few minutes (a push that changes only docs skips both). Never skip them with `--no-verify`, and never weaken a check to make it pass; fix the cause.

To run the checks yourself:

```
go run ./internal/dev verify
```

The last line says whether everything passed: modules, format, lint for every system, builds for every target, the tests with coverage and the race detector, dead code and known vulnerabilities. `--fast` skips the race detector, dead code and vulnerability checks while you work, but a pull request must pass the full run. The end-to-end tests run against a real sshd on Linux and macOS, and are skipped where `/usr/sbin/sshd` is missing. On Windows, `go run ./internal/dev wsl` runs every test in WSL, the end-to-end tests included; it needs a distribution with `apt-get`, `curl` and `gcc`, such as Ubuntu.

## What a pull request must meet

- It follows the repo's style and rules as they are, not your own: the layout and conventions in `.claude/rules/go.md`, the existing helpers rather than new copies, and no option, abstraction or dependency the change does not need. A new dependency needs a reason in the pull request.
- It never puts a user's files at risk: redit writes a server file only when the user applied and the content differs, never loses the user's edited copy, and never calls sudo or changes privileges, apart from setup's one offer that decision 0016 describes (`.claude/rules/safety.md`).
- Everything it prints is written to be heard: a status word first, such as Opened, Saved, Cancelled or Problem, one thing per line, the same wording for the same thing everywhere, no tables, box drawing, emoji or colour as the only signal, and a problem says what happened and what to do next. Every message is built in `internal/output`, and a test pins its exact wording.
- It has tests: every change in behaviour has one, and a fixed bug has one that fails without the fix. Tests fake editors and SSH, write only in temporary folders, never open a window, never touch the network outside the end-to-end harness, and never run anything as root (`.claude/rules/tests.md`).
- Its docs change with it, in the same pull request: every doc it affects, as CLAUDE.md's "Docs never go stale" lists, and one sentence for users in CHANGELOG.md under Unreleased when they would notice the change.
- It holds no personal details: no names, email addresses, host names, user names, home folder paths, key file names or addresses, in code, tests, docs or commit messages. Tests use user names such as `bob` or `alice`, and docs write SERVER or COMPUTER.
- It is based on the latest `main`: rebase onto it before you open the pull request, and again if `main` moves while it is open, rather than merging `main` into your branch. GitHub enforces this: `main` takes changes only through pull requests that are up to date with it and whose CI checks passed, merged by squash or rebase, so its history stays a straight line.
- It does one thing, in small commits, each with a [Conventional Commits](https://www.conventionalcommits.org/) subject, such as `fix(remote): keep the edited copy when the write fails`, and a body in plain complete sentences that says what changed and why.
- CI passes: for every pull request that changes code, GitHub Actions runs the same checks on Linux, Windows and macOS, and the tests of redit's packages on FreeBSD. On a first pull request, CI may wait for the owner to approve it. A pull request that changes only docs runs no CI, so the owner merges it by hand.
- Its description says, in plain sentences, what changed, why, and how it was tested, including anything you could not test, such as a system you do not have. Do not explain a change only through a screenshot or a table; the owner reads it with a screen reader.

## License

redit is licensed under the GNU General Public License, version 3 only (GPL-3.0-only), and contributions are accepted under the same license. A `Signed-off-by` line is welcome but not required.
