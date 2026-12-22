---
id: RD-4.5.3
title: redit-local ssh HOST runs ssh with a socket of its own for the connection
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T22:36:56Z'
updated_date: '2026-12-22T00:20:16Z'
labels: []
dependencies: []
parent_task_id: RD-4.5
ordinal: 71000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local ssh HOST [ssh arguments] reads the forward setup made for HOST from ssh -G HOST, makes a random ID, and runs ssh -P redit-local-ssh -R DIR/redit-NAME.ID.sock:127.0.0.1:PORT with the user's arguments, on the same terminal, returning ssh's exit status. A block of the old form, or none, is said with the command that fixes it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local ssh HOST connects with a socket name unique to the connection, makes no fixed forward, and redit on the server opens files through it; a host without setup's Match block is refused with what to run.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. core: SplitSSHArgs reads redit-local ssh's arguments as ssh does, options before HOST (with ssh's own list of options that take a value), HOST, then the command; ConnectionSocketFile(name, id); ConnectionForward checks the socket path fits 103 bytes and makes the -R value.
2. local: an SSHRun with Host, Options, Command, Name and Program (ssh): ssh -V must know tags; ssh -G with the options finds setup's forward for this computer's name (none: run setup), ssh -G -P redit-local-ssh must not show it (the Host form: run setup again); then a random 16-digit ID, and ssh OPTIONS -P redit-local-ssh -R DIR/redit-NAME.ID.sock:127.0.0.1:PORT -- HOST COMMAND on the same terminal, giving ssh's exit status, without killing ssh at Ctrl+C. -P given by the user is refused.
3. Main: redit-local ssh ..., usage, LocalUsage names it.
4. Tests: core tables; local with the test binary as a fake ssh; the Linux end-to-end test edits a file through redit-local ssh and a real sshd, with the fixed forward not made.
5. Docs: README, DESIGN, CHANGELOG, decision 0014 or research Update.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. redit-local ssh [ssh options] HOST [command] reads its arguments as ssh does (core.SplitSSHArgs), checks every ssh here is 9.4 or later as setup does, finds setup's forward of this computer's socket with ssh -G and the user's options, checks ssh -G -P redit-local-ssh does not show it (setup's Match form), then runs ssh -P redit-local-ssh OPTIONS -R DIR/redit-NAME.ID.sock:127.0.0.1:PORT -- HOST COMMAND on its own terminal and gives ssh's exit status (255 for a signal). Decisions: -P, -G, -O, -Q and -V are refused with lines of their own; ssh is not tied to ctx, so a Ctrl+C is ssh's to decide about; a stop during the checks ends without a word; the status is ssh's, an exception now named in .claude/rules/go.md and main.go.

Review: its blocker is fixed: the end-to-end check that no fixed forward is made went through the ssh master, which already held that forward, so it proved nothing; the edit through redit-local ssh now uses a connection of its own (ControlPath=none), after removing setup's socket, so only the connection's socket reaches the helper and the fixed socket coming back would fail the test. Bugs fixed: options after the host are read as ssh reads them (checked with ssh -G on 10.3p1 and 9.5p2: ssh web1 -p 2222 gives port 2222, not after a -- before the host); Q takes a value; every ssh's version is checked, as setup does, so the Host-form refusal never loops back to a setup that cannot help; the end-to-end part is skipped with a note where an ssh is older than 9.4. Should-fixes done: a -G failure case and a check of the -G arguments in the fake ssh, runWith closes its pipes on every path, the exit-status exception in go.md and main.go, tests.md's sockets, DESIGN's layout, testing and milestone lines, the research Update, these notes. Nice-to-haves done: -P before the user's options (checked: the first tag given wins, so a Tag of the user's own could otherwise bring setup's forward back), silence on a stop during the checks, 255 for a signal, ConnectionSocketFile moved to names.go, one exitStatus helper shared with server.go and the end-to-end test, DoctorResolveFailed renamed ResolveFailed, and the non-connecting options refused.

Checked by hand on this PC with dist\redit-local.exe, without connecting: no host (usage), -P (refused), a host setup has not prepared, and the owner's server, whose lines are the Host form (says to run setup again).

Manual check for the owner (needs the owner's OK, since it changes ~/.ssh/config and connects to the server): run dist\redit-local setup orderofdan.me, agree to replace setup's lines with the Match form, then dist\redit-local ssh orderofdan.me, and edit a file with redit; check that it opens in Notepad++, and that ssh orderofdan.me still works as before.

Docs updated: README step 6, DESIGN (commands, the redit-local ssh paragraph, layout, testing, milestone), CHANGELOG, .claude/rules/go.md and tests.md, the research doc's Update.

Checked live on the owner's server, 2026-12-21, with the owner's OK: dist\redit-local.exe setup orderofdan.me (from PowerShell, Windows' ssh 9.5p2) replaced redit on the server and rewrote setup's lines to the Match form after asking. A scratch redit-local run with the test binary as the editor answered on 23348. dist\redit-local.exe ssh -tt orderofdan.me with a remote command: the server held only redit-desktop-p55cggb.<ID>.sock for the connection, no fixed socket; redit opened ~/rdcheck/x.txt through it, Enter applied, it printed Saved x.txt, the file held the edit, and redit-local ssh exited 0. Plain ssh orderofdan.me still made the fixed socket. redit removed the stale fixed socket and said so. The command line seen on this PC was ssh -P redit-local-ssh -tt -o BatchMode=yes -R /run/user/1000/redit-desktop-p55cggb.<ID>.sock:127.0.0.1:23348 -- orderofdan.me CMD. Found: when redit-local.exe itself is killed, as the check's first attempt did by a timeout, its ssh.exe child goes on running and keeps the session open (drafted); closing the console kills both, so normal use is not affected. Everything made was removed: ~/rdcheck, the sockets, the orphaned ssh, the scratch helper and its session folder; the server's redit stays at the new build and ~/.ssh/config at the Match form, as the owner allowed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local ssh [ssh options] HOST [command] connects as ssh does, with a socket of its own for the connection, redit-NAME.ID.sock beside setup's, and without setup's fixed forward, so a socket an earlier connection left behind never stops redit from reaching this computer. It needs OpenSSH 9.4 or later for every ssh here and setup's Match lines, and says what to run otherwise. Still for the owner: a real connection to their server after running setup again, which needs their OK.
<!-- SECTION:FINAL_SUMMARY:END -->
