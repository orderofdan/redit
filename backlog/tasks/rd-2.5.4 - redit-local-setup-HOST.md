---
id: RD-2.5.4
title: redit-local setup HOST
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T18:51:21Z'
updated_date: '2026-12-19T20:29:54Z'
labels: []
dependencies: []
parent_task_id: RD-2.5
ordinal: 33000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Creates this computer's key when there is none (32 random bytes, 64 hexadecimal digits, readable only by the user: an access list on Windows, 0600 elsewhere), probes the server, lists each change to the SSH config and the server and asks before each, makes the approved ones, and says what it did. A second run finds nothing to change and says so. A key of the same name on the server that differs is replaced only after asking.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Setup shows each change and asks before making it; a change the user declines is not made.
- [x] #2 Running setup twice changes nothing the second time.
- [x] #3 A redit-local built by go run ./internal/dev dist holds redit for both Linux processors, which setup installs; checked by a test or a recorded size and run.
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
1. private_*.go: writePrivateFile makes a new file readable only by the user (O_EXCL and 0600 on Unix; CreateFile with O:SID D:P(A;;FA;;;SID) on Windows). key.go: CreateKey writes 32 random bytes as 64 hexadecimal digits.
2. setup.go: Setup with the host, computer name, port, key and config files, a Server, a resolver for ssh -G and the answers; Run checks the host, creates the key when asked, probes, lists each change and asks, installs the agreed server changes, writes the SSH config in place after checking it did not change, checks it with ssh -G and puts the old one back if ssh cannot read it.
3. output: the change lines, the question, Done and Unchanged, and the config problems.
4. main.go: redit-local setup HOST.
5. Tests: the whole flow with a fake server and resolver (and on Linux the real scripts), declining each change, a second run that changes nothing, a key of another computer, a config ssh rejects; key creation privacy per system.
6. Docs: README, DESIGN, CHANGELOG, the owner's manual steps.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/local/setup.go: Setup.Run checks the host (BadHost); reads this computer's key, or, after asking, makes it when there is none (ChangeCreateKey) or a new one when the file does not hold a key (ChangeReplaceLocalKey), with CreateKey: 32 random bytes as 64 hexadecimal digits in a new file only the user can read (O_EXCL and 0600 on Unix; CreateFile with O:SID D:P(A;;FA;;;SID) on Windows); a refusal ends setup, a key another setup made at the same moment is read. It probes the server and picks the redit for its processor; works out its SSH config block before asking anything, refusing a socket path with a character ssh rejects (SocketPathBadCharacter) or too long (SocketPathTooLong), a broken block (ConfigBrokenBlock) or a config that is not plain text (ConfigNotPlainText); then asks about each server change (ChangePrivateDir only for an open ~/.redit, since copying the key makes a missing one private; ChangeInstallRedit to install or replace; ChangeCopyKey, or ChangeReplaceKey for another computer's key of the same name), and the config last (ChangeConfig, add or replace). Answers are read by a goroutine only while a question waits, never while ssh runs; only y or yes agrees, the end of the input is no, and Ctrl+C at a question ends setup with SetupStoppedAtQuestion and nothing changed. Making the local key does not count as a change on the server. With nothing needed it says Unchanged without asking; with nothing agreed, Cancelled. It installs the agreed server changes in one connection with the probe's checksums, then writes the config: after checking it did not change meanwhile (ConfigChangedMeanwhile) and that setup was not stopped (SetupStoppedBeforeConfig), it keeps a private copy of the old config beside the key, named with the time and the process, makes ~/.ssh private when it is not there, writes the config in place or as a new private file, and checks with ssh -G HOST that the forward is there. Any failure, or a stop during the check, puts the old config back (removing a new one and a ~/.ssh setup made) and says why: ConfigNotWritten, ConfigRestored with ssh's own line, ConfigNotUsed when ssh reads the config without setup's lines, or the stop; if putting it back fails, ConfigNotRestored names the copy, or ConfigNewNotRemoved says to delete the new file. The copy is deleted once the config is right or restored. It ends with Done, or Partly when some changes were declined. main.go: redit-local setup HOST (SetupUsage without exactly one host), with the port from the settings even when no editor is set, which setup does not need (LoadSettings returns the settings with SettingsNoEditor), the key beside the sessions folder, ~/.ssh/config, the computer's name from its host name, answers from standard input, ssh's messages to standard error, and SIGHUP caught as well as SIGINT and SIGTERM. LocalUsage names setup and run.

Tests on every system with a scripted server: a bad host; a declined key; a broken key replaced; nothing needed, so nothing asked; eight patterns of answers, each checking the exact install script against core.InstallScript, whether the config holds the forward, the number of changes listed, the status and the last line, including an open ~/.redit kept open or made private; another computer's key; Ctrl+C at the key's question (no key made) and after agreeing one change (nothing sent); no answer being read while ssh runs; the private copy present while ssh -G checks and gone after; a config ssh rejects, or reads without setup's lines, put back, and a new one removed with its folder; a write that fails after emptying the config, put back; a config that cannot be put back, with the copy named; a new config that cannot be removed; Ctrl+C during the check; a config edited while setup asks; each refusal's line; RunSetup reaching the host check without an editor set; LoadSettings returning the port with SettingsNoEditor; key privacy on Windows (owner, protected, access by SID) and Unix (0600 with umask 0), never replacing an existing key. On Linux, the whole flow through a fake ssh running the real scripts and the real ssh -G -F reading the config, twice (four changes made, then Unchanged with nothing asked), and a home of /home/a b/50%off whose quoted line with %% the real ssh -G reads. Every setup line is pinned in output/setup_test.go. Ran go run ./internal/dev dist: dist/redit-local.exe is 11,966,976 bytes against 4,556,800 for a plain build, the two embedded Linux programs, and internal/local/dist holds only its README afterwards; this meets the criterion carried over from RD-2.5.1. The full verify passes; the tests pass on Windows and in WSL.

Two reviews: the first found 2 blockers, 7 bugs, 8 should-fix and 5 nice-to-have; the second 2 blockers, 5 bugs, 7 should-fix and 7 nice-to-have. All are fixed as described, except RunSetup with a missing home folder, which has no test, and the Windows console's behaviour when Ctrl+C ends a pending read, which the on-demand reader and the context checks before installing and writing narrow but which is not tested. New task RD-7: offer to set VISUAL and EDITOR in the server's profile, which DESIGN promised. Docs: README (Trying it), CHANGELOG, CLAUDE.md status, DESIGN (Preparing a server; the EDITOR and StreamLocalBindUnlink offers marked as not built), SETTINGS (setup no longer later).

Manual check for the owner, with RD-2.7: run dist\redit-local.exe setup HOST against a real server with NVDA; check each Change line and question reads clearly, answering y and n works, a password or host-key question from ssh during setup is heard and answered, and a second run says Unchanged.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local setup HOST makes this computer's key if needed, probes the server with the user's own ssh, lists each change it would make and asks before each, installs the agreed parts on the server, and writes its lines in the SSH config in place, keeping a private copy while it does and putting the old config back if ssh cannot use the new one. A second run changes nothing. redit-local built with go run ./internal/dev dist carries redit for both Linux processors. The owner tries it in RD-2.7.
<!-- SECTION:FINAL_SUMMARY:END -->
