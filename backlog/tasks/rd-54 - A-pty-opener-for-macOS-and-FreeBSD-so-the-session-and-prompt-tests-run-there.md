---
id: RD-54
title: A pty opener for macOS and FreeBSD, so the session and prompt tests run there
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-23T03:17:26Z'
updated_date: '2026-12-23T15:14:46Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-52.1's review: session_linux_test.go and prompt_linux_test.go open a pty with Linux ioctls (TIOCSPTLCK); on macOS /dev/ptmx with TIOCPTYGRANT, TIOCPTYUNLK and TIOCPTYGNAME would let CI run them there, with discardInput through TIOCFLUSH; on FreeBSD posix_openpt.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The prompt and session tests of internal/remote, which drive redit through a pseudo-terminal, run on Linux, macOS and FreeBSD, in CI on each.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-23, review fixes: the session tests' socket folders come from socketDir under /tmp, since macOS's 103-byte socket paths are shorter than t.TempDir's there; TestEditRefusesFiles resolves its temporary folder, since macOS's /var is a link to /private/var and redit names a link's target by its real place; openPty skips only when no pseudo-terminal can be opened and fails on any later step; FreeBSD's master is opened with O_CLOEXEC; Linux and FreeBSD share slaveName (TIOCGPTN), macOS and FreeBSD share getTermios (TIOCGETA); TestEditUnchangedTwice sets the file's time to a fixed past one first, so a write is seen however coarse the clock; the darwin direct ioctl's note says why. kept_linux_test.go and create_linux_test.go also drive redit through the pty and now run on the three systems too (kept_edit_unix_test.go, create_unix_test.go, the umask read once with syscall.Umask before any test). Left for a task: the FreeBSD job runs as root, so the permission tests skip there. Docs: .claude/rules/tests.md (the socket folders' exception, the pty on three systems), docs/research/macos-freebsd-servers.md Update. Tests: WSL, lint for linux, darwin and freebsd; CI on macOS and FreeBSD next.

2026-12-23: the first FreeBSD run found that when the pseudo-terminal's master closes, as when an SSH connection drops, FreeBSD's slave is gone and restoring its mode fails with ENXIO, where Linux and macOS give EIO, so redit said 'restore the terminal: device not configured' after the cancel. inputEnded now counts ENXIO as well; TestAskInputEnds is the regression test on FreeBSD, and TestInputEnded pins each error. macOS's run was cancelled by the next push.

2026-12-23: the macOS run found two more socket folders under t.TempDir (TestConnectRemovesStale's outside folder, TestEditSameComputerTwice's second folder), now from socketDir; and TestEditFallsBack's subtest with more files than redit opens at once hung, since its fallback line names 21 files by their full paths, more than macOS's terminal holds, and the test never read it, so redit's write blocked; the test now reads the line.
<!-- SECTION:NOTES:END -->
