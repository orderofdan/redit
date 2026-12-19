---
id: RD-2.5.3
title: Prepare the server over ssh
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T18:51:21Z'
updated_date: '2026-12-19T19:47:39Z'
labels: []
dependencies: []
parent_task_id: RD-2.5
ordinal: 32000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Through the system's ssh: one connection reads the server's processor, user ID, home folder and whether /run/user/UID exists, and what redit already installed there (checksums of the key and the program); a second connection makes only the approved changes: the key in ~/.redit/keys/NAME.key (0600, folders 0700), ~/.redit (0700) when there is no /run/user/UID, and redit in ~/.local/bin/redit (0755), each written to a temporary name and renamed, then checked by checksum. ssh is behind an interface that tests replace.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The probe and the changes run through ssh with a fixed script; tests check the script against a fake ssh that runs it in a temporary home with sh.
- [x] #2 The key is 0600 in a 0700 folder, ~/.redit is 0700, and a change whose checksum does not match is reported.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
core/server.go: ProbeScript, ParseProbe, Sum, SocketDir, InstallScript (base64 here-documents, written to a new name and renamed, ending with the probe); local/server.go: the Server interface, SSH (ssh -T -- HOST sh -s), ProbeServer (refusing a server that is not Linux), InstallOnServer (checking by checksum), ServerProblem and the lines; tests with fake answers everywhere and the real scripts under sh on Linux.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/core/server.go: ProbeScript(name) refuses a name ComputerName could not give (ErrBadName), then prints, after a line break and a marker line, the commands setup needs that are missing (uname id sha256sum base64 cut stat), the system, processor, uid and home, whether /run/user/UID exists, the state of ~/.redit and its keys folder (missing, private when both are mode 700, open, or link when either is a link), and the SHA-256 of ~/.redit/keys/NAME.key and ~/.local/bin/redit, read on standard input, or none when nothing is there, or unreadable when it is there but not a readable file. Values are printed with printf, so backslashes stay as they are. ParseProbe reads only what follows the marker, the last value of each key winning, so a login greeting with or without a line break, or a fake marker before the real one, is harmless; it gives Missing with System and Machine when commands are missing, and ErrProbe when a value is missing or cannot be right. InstallScript(Install) is one brace group, read whole before it runs: set -eu; an EXIT trap removes the .new names, and HUP, INT and TERM exit through it; it refuses ~/.redit or its keys folder as a link (exit 4); it checks every file it will replace against the probe's checksum before writing anything (exit 3); it makes the keys folder with umask 077 and chmods both folders 700 only when agreed (MakeDir); each file is decoded from base64 in a here-document into NAME.new with umask 077, chmodded (key 600, redit 755) and renamed over the old one; ~/.local/bin is made with the default umask; the probe follows. internal/local/server.go: SSH runs ssh -T -o ClearAllForwardings=yes -o ForwardX11=no -o ForwardAgent=no -o RemoteCommand=none -- HOST 'sh -s' with the script on standard input, copies ssh's standard error to the user's terminal, waits at most 5 seconds for ssh's children after it ends, and tells a missing ssh (NoSSH), a stop (the context's error), a failed connection (255) and a failed script apart. ProbeServer refuses, in this order, a server that is not Linux, missing commands, a link, and an unreadable key or redit. InstallOnServer maps exit 3 to ErrChanged and 4 to ErrReditDirLink, marks other failures as the install's, and checks the checksums afterwards (ErrNotInstalled). ServerProblem gives each its own line in output/setup.go, including Cancelled for a stop, the probe's and the install's failures in their own words, and SetupFailed for anything else. Tests: core's parsing (greetings, CRLF, a fake marker, missing commands, unreadable sums, refusals), the socket folder, checksums, refused names, and the install script's order and base64; local's line for each error with fake answers; on Linux every script runs for real through a fake ssh first on PATH that plays the server with sh in a home named a b'c, with the exact ssh arguments pinned: install of key and redit with their modes and content, a second probe seeing both, an install of nothing; a base64 that fails at once (nothing changes) or after the key (new key, old redit), with no .new file left; redit changed since the probe (the key keeps its old bytes); another computer's key changed since the probe; an open and a linked ~/.redit; a key of mode 000 and a folder in redit's place; a failed connection whose message also reaches the terminal, a stop, and no ssh. Measured in WSL with the real 3,805,344-byte redit: the 5,140,653-byte script runs in 2.7 seconds under bash -s and 0.1 under dash -s, writing the same bytes. Nothing connected to a real server; RD-2.6 tests it with sshd. Two reviews: the first found 1 blocker, 4 bugs, 11 should-fix and 9 nice-to-have, the second 3 bugs, 7 should-fix and 8 nice-to-have; all are done, except DRAFT-16 (define the server's layout once for setup and redit), and the ControlMaster and RemoteCommand checks noted on RD-2.6. Not tested: cancelling ssh in the middle of a run, and busybox ash. Manual check for the owner, with RD-2.7: on Windows, run setup for a server that asks for a password or a new host key, and check the question is heard and can be answered. Docs: DESIGN (how setup prepares the server), .claude/rules/safety.md (setup's own files are the exception to writing in place), decision 0004 (Update 2026-12-19).

Definition of Done: item 2, verify --fast passes, and the full verify's dead-code step flags this until RD-2.5.4 calls it. Item 5 does not apply to the user's edited files; setup's own files on the server are either unchanged or fully replaced, as tested. Item 7: users see nothing until RD-2.5.4.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
setup reaches a server with the user's own ssh, without forwarding, and runs two fixed scripts on sh -s: a probe that reads the system, processor, user, home, runtime folder, the state of ~/.redit, missing commands and the checksums of what is installed; and an install that checks everything is as the probe saw it, then writes the key and redit under new names and renames them, so each file is either unchanged or fully replaced, and reports the checksums to be checked. Every failure has a plain line.
<!-- SECTION:FINAL_SUMMARY:END -->
