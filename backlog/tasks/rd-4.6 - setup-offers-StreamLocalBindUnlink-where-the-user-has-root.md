---
id: RD-4.6
title: setup offers StreamLocalBindUnlink where the user has root
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-21T01:43:13Z'
updated_date: '2026-12-22T23:32:00Z'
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
- [ ] #1 Where the server's sshd does not set StreamLocalBindUnlink for the user, setup offers to, showing the lines, and makes the change only after a yes: as root through sudo, whose own password prompt, if it asks, is answered in the terminal, so redit-local never handles the password.
- [ ] #2 The change is a drop-in its Match block closes with Match all, checked with sshd -t and sshd -T before a reload, removed again when a check fails, and undone by itself after a reload unless a new login works; where it cannot be made, setup says the commands instead.
- [ ] #3 doctor HOST says whether StreamLocalBindUnlink is on for the user, and a decision record covers setup running sudo.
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

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Research first: where sshd_config includes its drop-ins on supported distributions, the service name and reload, socket activation on Ubuntu, systemd-run for the undo timer, sudo's prompt through ssh -t. Then core: the drop-in's text and the probe's check (sshd -T needs root; read the files instead, or ask the server's sshd as the user?). local: the offer, the ssh -t step, the check of a new login, the undo; output lines; doctor. Decision record; DESIGN, safety rule, README; e2e where possible with the test sshd.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Deferred to a draft on 2026-12-21 (owner). redit-local ssh (RD-4.5) already keeps a socket an earlier connection left behind from blocking the forward, for every connection made through it, without root or any server change, and redit removes stale sockets for plain ssh and says to reconnect (RD-3.4). This task would change a system service on each server: sudo, an edit of the sshd config in a Match block, whose placement among sshd_config.d files is easy to get wrong, sshd -t and a reload, which can lock out new logins if it goes wrong, and testing it live needs the owner's OK each time. Worth doing only if stale sockets with plain ssh still cost the owner in practice.

Owner, 2026-12-22: wants the fix both on their server now and built into setup. Applied on the owner's server the same day by the Claude session, at the owner's explicit request, an exception to the rule against running sudo on the owner's machines for this change: a drop-in 90-redit.conf with Match User bob, StreamLocalBindUnlink yes, Match all; sshd -t passed; sshd -T showed yes for that user and no for another, with the hardening settings unchanged; a systemd-run timer was armed to remove the file and reload sshd after two minutes, then sshd was reloaded, a fresh login worked without the forwarding warning, and the timer was cancelled. On that server (Debian 13, OpenSSH 10.0p2) the main config includes sshd_config.d/*.conf at its top, so the drop-in's Match block must end with Match all (docs/research/ssh-socket-forwarding.md, Update 2026-12-22).

Progress 2026-12-22: core.UnlinkDropInText, UnlinkScript (a template filled with quoted values), UnlinkWord, and the words the script prints; TestUnlinkScript runs the real script in sh with fake sshd, systemctl and systemd-run for done, no new login, already on, a file in its place, sshd -t refusing, another setting winning, and no systemd; it passes in WSL. Next: the probe's lines, setup's offer and root step through ssh -t, doctor's line, output, docs.
<!-- SECTION:NOTES:END -->
