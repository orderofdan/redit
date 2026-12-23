---
id: RD-4.6
title: setup offers StreamLocalBindUnlink where the user has root
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T01:43:13Z'
updated_date: '2026-12-23T00:45:11Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-4
ordinal: 58000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Released sshd versions leave the socket behind; StreamLocalBindUnlink yes for the user removes the problem. Where the user has root on the server, setup offers to add a Match User block to the sshd config, checks it with sshd -t, and reloads sshd, asking first (docs/research/ssh-socket-forwarding.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Where the server's sshd does not set StreamLocalBindUnlink for the user, setup offers to, showing the lines, and makes the change only after a yes: as root through sudo, whose own password prompt, if it asks, is answered in the terminal, so redit-local never handles the password.
- [x] #2 The change is a drop-in its Match block closes with Match all, checked with sshd -t and sshd -T before a reload, removed again when a check fails, and undone by itself after a reload unless a new login works; where it cannot be made, setup says the commands instead.
- [x] #3 doctor HOST says whether StreamLocalBindUnlink is on for the user, and a decision record covers setup running sudo.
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
Research first: where sshd_config includes its drop-ins on supported distributions, the service name and reload, socket activation on Ubuntu, systemd-run for the undo timer, sudo's prompt through ssh -t. Then core: the drop-in's text and the probe's check (sshd -T needs root; read the files instead, or ask the server's sshd as the user?). local: the offer, the ssh -t step, the check of a new login, the undo; output lines; doctor. Decision record; DESIGN, safety rule, README; e2e where possible with the test sshd.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Deferred to a draft on 2026-12-21 (owner). redit-local ssh (RD-4.5) already keeps a socket an earlier connection left behind from blocking the forward, for every connection made through it, without root or any server change, and redit removes stale sockets for plain ssh and says to reconnect (RD-3.4). This task would change a system service on each server: sudo, an edit of the sshd config in a Match block, whose placement among sshd_config.d files is easy to get wrong, sshd -t and a reload, which can lock out new logins if it goes wrong, and testing it live needs the owner's OK each time. Worth doing only if stale sockets with plain ssh still cost the owner in practice.

Owner, 2026-12-22: wants the fix both on their server now and built into setup. Applied on the owner's server the same day by the Claude session, at the owner's explicit request, an exception to the rule against running sudo on the owner's machines for this change: a drop-in 90-redit.conf with Match User dan, StreamLocalBindUnlink yes, Match all; sshd -t passed; sshd -T showed yes for that user and no for another, with the hardening settings unchanged; a systemd-run timer was armed to remove the file and reload sshd after two minutes, then sshd was reloaded, a fresh login worked without the forwarding warning, and the timer was cancelled. On that server (Debian 13, OpenSSH 10.0p2) the main config includes sshd_config.d/*.conf at its top, so the drop-in's Match block must end with Match all (docs/research/ssh-socket-forwarding.md, Update 2026-12-22).

Progress 2026-12-22: core.UnlinkDropInText, UnlinkScript (a template filled with quoted values), UnlinkWord, and the words the script prints; TestUnlinkScript runs the real script in sh with fake sshd, systemctl and systemd-run for done, no new login, already on, a file in its place, sshd -t refusing, another setting winning, and no systemd; it passes in WSL. Next: the probe's lines, setup's offer and root step through ssh -t, doctor's line, output, docs.

Built 2026-12-22, through two reviews. Correction to the note above: the drop-in keeps Match all, which OpenSSH 10.0 does not need but older versions were not checked for, and a check that another user's sshd -T output is unchanged guards the rest. First review (4 blockers, 9 bugs): the proof login shared a ControlMaster connection made before the reload, so it now runs alone with ControlPath=none, ControlMaster=no, BatchMode=yes and a timeout; the question shows the lines; Match all restored; RunAsRoot tested through a fake ssh, with TestMain turning running as root off for every other test; a key pressed while waiting could hide a marked line, so echo is off and each marked line starts on its own; a dropped connection now gets its own line, apart from sudo refusing; the timer is armed before anything is written and a trap undoes what was done on a hang-up or Ctrl+C; a user ID without a name no longer fails the probe, and names are checked before they go into a root file; root reads the proof file as the user through runuser; a missing or unread drop-in folder has its own word and by-hand commands; doctor says what the probe saw, with a line for when it cannot see; ssh -t is not tied to a context, so it puts the terminal back; LogLevel=ERROR; the script travels as one word of base64, which csh login shells accept. Second review (1 blocker, 3 bugs): the trap is tested by sending SIGHUP and SIGINT to the script's process group; markedLines passed a line that began like the mark and ended without being it only with the next line, which could hide a marked one; password logins are told the check cannot work for them and pointed to redit-local ssh; by-hand text says reload sshd rather than systemctl; the script removes the proof file as the user, so setup opens no extra connection; the drop-in is created empty before it is filled, so a failed write is removed too; text before a marked line is written first; the raw-terminal line goes through output.SayRaw; a keepalive on the root connection; the user-name line names redit-local ssh; tests check that sudo is the fake, runuser's arguments, an earlier nonce, a timer that will not start or stop, and a wrong nonce through setup. Tested: core in WSL (the script through the base64 command and a fake sudo, every path), local (setup's step with a fake server, the ssh arguments through a fake ssh), output pins, verify, and WSL with the end-to-end tests, which give setup a server that cannot run as root. Not yet tested: the step on a real server; asked of the owner next. Docs: DESIGN, README, CHANGELOG, safety and tests rules, decision 0016, the research.

Live check 2026-12-22 on the owner's server (Debian 13, OpenSSH 10.0p2), with the owner's go-ahead: the drop-in made by hand earlier was removed and sshd reloaded (sshd -t passed, the setting back to no, the forwarding warning back, logins fine); then redit-local setup, built from 90e7670 and run from this PC with Windows' OpenSSH, offered the change and, after a yes, said Checking, then Done. The drop-in is setup's, mode 644, with Match all; sshd -T says yes for the owner's user and no for another; no undo timer is left; the proof file is gone; and a plain ssh login no longer warns. sudo there needs no password, so its prompt was not seen; a server whose sudo asks is the owner's manual check. setup also replaced the server's redit with the 90e7670 build, which the Windows and Mac copies of redit-local will report as different until rebuilt.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local setup offers to let sshd replace a leftover socket, for the user, through sudo whose own prompt takes any password; the change is checked with sshd, undone by a timer and a trap unless a new login proves logins work, and doctor says what it can see. Checked live on the owner's server.
<!-- SECTION:FINAL_SUMMARY:END -->
