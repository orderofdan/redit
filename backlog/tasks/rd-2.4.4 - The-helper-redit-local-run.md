---
id: RD-2.4.4
title: 'The helper: redit-local run'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T16:59:01Z'
updated_date: '2026-12-19T18:28:31Z'
labels:
  - local
milestone: m-1
dependencies: []
parent_task_id: RD-2.4
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
cmd/redit-local run listens on 127.0.0.1 only, on the configured port, runs the handshake for each connection, and serves its session: open writes the files and launches the editor, fetch returns their content, done deletes or keeps the folder. A port that is taken, or reserved by Windows for Hyper-V or WSL, gets a message that says so and names the fix.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The helper listens only on 127.0.0.1 and serves nothing before the handshake.
- [x] #2 The helper listens on port 23348 by default, the port can be changed in the settings, and a taken or reserved port gets a message that says so and names the fix.
- [x] #3 A session opened, fetched and finished through the helper works with a fake editor, and a stranger without the key is refused.
- [x] #4 A saved or unchanged session deletes its folder; a cancelled or failed one keeps it and the message names its path.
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
1. proto.ParseKey: 64 hexadecimal digits to a key, used by redit's readKey and the helper, so the format is checked in one place.
2. internal/local/key.go: KeyFile is the computer's key next to the sessions folder (%LOCALAPPDATA%\redit\key, ~/Library/Application Support/redit/key, ~/.local/state/redit/key); ReadKey reads it. Decision 0008 gets a dated update for where the computer's own key lives.
3. internal/local/listen.go: Listen on 127.0.0.1:PORT only; a port in use, or reserved by Windows (WSAEACCES), gets its own line naming the fix (per-OS error checks).
4. internal/local/helper.go: Helper.Serve accepts connections until stopped; each runs the handshake under a 10-second deadline, then waits for open, makes a session, writes the files, starts the editor, answers opened; fetch reads the copies; done deletes the folder after saved or unchanged and keeps it otherwise, naming its path; a lost connection keeps it too. A failed open removes the folder and answers with an error. Old folders are removed when the helper starts, before any session is open.
5. internal/local/main.go and cmd/redit-local: redit-local run loads the settings and key, listens, serves until Ctrl+C; other arguments get a usage line.
6. Lines in internal/output, pinned. Tests: a fake redit over net.Pipe or a real 127.0.0.1 listener drives open, fetch and done with the fake editor; a stranger without the key gets nothing; listen errors; keep versus delete.
7. CHANGELOG: redit and redit-local can edit a file for the first time.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the RD-2.4.2 review: Session.Write and Read take an index; pass only the helper's own indexes, never one taken from a message. Deciding to keep or delete a session's folder, and naming its path, is this task's.

From the RD-2.4.2 review: when the helper runs RemoveOld, it must skip session folders it still has open, so a session left open for more than 14 days keeps its edited copy.

Built: proto.ParseKey (64 hexadecimal digits, used by redit's readKey and the helper, so the key's format is checked in one place). internal/local/key.go (KeyFile beside the sessions folder; ReadKey; KeyError with a missing and a not-valid line). listen.go with listen_windows.go and listen_other.go (Listen on 127.0.0.1 only through net.ListenConfig; ListenError tells a port in use, EADDRINUSE or WSAEADDRINUSE, from one Windows reserves, WSAEACCES). helper.go (Helper.Serve accepts until its context ends, then closes the listener and every connection and waits for the sessions; each connection gets 10 seconds for the handshake and 30 for open; a wrong key or another version is said, other strangers are dropped silently; open makes the session, writes the copies and starts the editor, removing the folder and answering not-opened if any of that fails; the editor's wait runs in the background; fetch reads the copies, answering not-read with a local line when one cannot be read; done saved or unchanged removes the folder, anything else, including a lost connection, keeps it and names its path). main.go (Main takes run only; Run reads settings, the key and the places, removes old session folders before any session is open, listens, says Ready and serves until Ctrl+C or SIGTERM). cmd/redit-local calls local.Main. Lines in internal/output/helper.go, with Ready and Kept added to the status words; output.Out for status lines.

Tests: a fake redit over real 127.0.0.1 connections, with the test binary as the editor: a session ending saved, unchanged, cancelled, failed and with the connection closed, checking the copy's content, the edited copy fetched, the lines said and whether the folder stays; an editor that does not start (redit gets not-opened, the line names it, no folder is left); a copy too large to read (not-read, the line, and the session still ends kept); a stranger with the wrong key (ErrWrongKey on its side, the line on the helper's) and one that sends open before the handshake (no reply, no session). Listen is on 127.0.0.1, a port in use gives its line, a Windows WSAEACCES is told apart; ReadKey reads a good key and gives the missing and not-valid lines; Run fails without an editor or key, then with settings and a key says Ready on the configured port and returns 0 when stopped; Main refuses anything but run. Every line pinned. The full verify passes, dead code included, so RD-2.3.4, RD-2.4.1 to RD-2.4.3 and this task can be pushed together. Tests pass on Windows and in WSL.

Docs: DESIGN (the helper's deadlines, strangers, not-opened, the key's place, old folders at start), PROTOCOL (not-opened and not-read), decision 0008 (Update 2026-12-19, where the computer keeps its key), CHANGELOG (redit, redit-local run and settings, under Added), output's package comment (status words). Not covered here: an end-to-end edit from redit through SSH to the helper is RD-2.6; the key's privacy on this computer is set by setup in RD-2.5.

Review: 2 blockers, 4 bugs, 7 should-fix, 8 nice-to-have. Blockers: TestHelperStopped stops the helper mid-session and checks Serve returns nil, the Kept line says redit-local was stopped, and the copy stays; TestHelperDeadlines runs serve over net.Pipe in a synctest bubble and checks a silent stranger is let go at 10 seconds, not before, and a redit that passes the handshake but sends no open at 30 more, with no session folder. Bugs: Run listens before RemoveOld, so the port is the single-instance lock (TestRunSecond: a held port and an old folder; the second run says PortInUse and the folder stays); the Kept line names each copy's full path (hosts at ...\1\hosts) and why (cancelled, failed, connection ended, helper stopped); an accept failure closes the listener at once, says AcceptFailed, then waits for the sessions and returns the error, which Run no longer words as a listen failure; a connection accepted as the helper stops is closed. Should-fix: not-opened and not-read are proto.CodeNotOpened and CodeNotRead, and redit says NotOpened (file named) for the first and, for the second, CopyNotRead and asks again instead of failing, as for an edited copy that is not text (TestEditCopyNotRead in WSL); HelperNotRead names the copy and says to press Enter again, with its own line for a copy larger than 8 MiB; a stopped helper gives its own reason; on Linux and macOS EACCES is a privileged port with PortPrivileged (TestPortPrivileged ran in WSL on port 1); TestHelperSession checks through an unexported editorExited hook that the fake editor exited and was started with the session's copy, so no child outlives a test; README and CLAUDE.md status lines updated. Nice: olderOf shared by both version lines; one server() for from and on; itoa throughout; names and paths built once; every send after open has a 30-second write deadline; Main takes its writers, so its test reads the usage line and prints nothing. Drafts: draft-13 (refuse a local key others can read; share key reading), draft-14 (limit files per open and sessions at once). Not done: an unexpected message type still ends as failed while a message the decoder rejects ends as connection ended; both keep the copy, so only the reason differs.

Manual check for the owner, once setup exists (RD-2.5, RD-2.7): run redit-local run in Windows Terminal and listen to the Ready line with NVDA; run redit on a server and check Notepad opens the file and NVDA reads the Opened line; cancel with C and check the Kept line reads the copy's full path clearly; start a second redit-local run and check the port-in-use line.

Second review: 1 blocker, 1 bug, 5 should-fix, 5 nice-to-have; all done except two moved to drafts. Blocker: TestServeAcceptFails (a fake listener whose Accept fails: Serve returns the error, says AcceptFailed and has closed the listener) and TestServeAcceptedAtStop (Accept cancels the context and returns a pipe: Serve returns nil, the pipe gets nothing and its end). Run's exit 1 after a Serve error is one line on top of TestServeAcceptFails and has no test of its own. Bug: README says each side is tested against a stand-in for the other, and that RD-2.6 tests both together. Should-fix: proto.Reported(err, code), tested, replaces four copies of the code check; lines, placesIn, writeFiles, writeSetup and freePort live in helpers_test.go, and TestRun and TestRunSecond use them; TestSendDeadline checks under synctest that a reply nobody takes fails at 30 seconds, not before; listen_other.go's comment names Linux's ip_unprivileged_port_start only, and SETTINGS says Linux refuses ports below 1024 by default (macOS is not claimed either way: TestPortPrivileged skips where port 1 can be used); TestRun checks an old folder is removed at start. Nice: KeptBecause words its reasons through a switch with connection-ended as the default, and the saved and unchanged rows leave it out; CopyNotRead uses problem() and shares lookWhy with lookAtHelper; startAgain and setupEachTime are shared next steps; after a save whose folder cannot be removed, the Saved line comes before the problem. Moved to DRAFT-14: retry temporary accept errors. The full verify passes; tests pass on Windows and in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local run is the helper: it listens on 127.0.0.1 only, port 23348 by default, runs the handshake, opens each file redit sends in the configured editor, sends the edited copy back on fetch, and after done deletes the copy (saved, unchanged) or keeps it and names its full path (cancelled, failed, connection ended, helper stopped). Strangers are dropped, wrong keys and versions are said, ports in use, reserved by Windows or privileged on Linux get their own lines, and a second redit-local run stops at the taken port before touching anything. redit now asks again when the helper cannot read a copy. The owner can try it once setup exists (RD-2.5); the manual check is in the notes.
<!-- SECTION:FINAL_SUMMARY:END -->
