---
id: RD-4.5.1
title: redit finds a socket named for one connection, and removes dead ones quietly
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T22:36:54Z'
updated_date: '2026-12-21T22:47:00Z'
labels: []
dependencies: []
parent_task_id: RD-4.5
ordinal: 69000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local ssh names each connection's socket redit-NAME.ID.sock, with ID 16 hexadecimal digits. redit on the server pairs it with NAME's key like redit-NAME.sock, prefers it by the ancestor check as before, and removes dead ones of these without a line, since every connection leaves one behind.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit lists redit-NAME.ID.sock sockets with NAME's key, connects through them as through redit-NAME.sock, and removes dead ones silently while still saying when it removes a dead redit-NAME.sock.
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
1. core.SocketName also reads redit-NAME.ID.sock (ID 16 lowercase hexadecimal digits; a dot never appears in a computer's name) and says the socket is for one connection.
2. remote: sockets keeps that, and removeStale removes a dead one-connection socket without listing it in Removed, so no line is said for it; one that cannot be removed is still said.
3. Tests: SocketName table and fuzz, sockets listing, Connect removing a dead one-connection socket silently beside a dead redit-NAME.sock that is said, in WSL.
4. Docs: DESIGN, decision 0008 Update, PROTOCOL if it names sockets.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. core.SocketName also reads redit-NAME.ID.sock, ID being 16 lower-case hexadecimal digits after a dot, which no computer's name has, and says the socket is for one connection; remote's sockets pairs it with NAME.key, and removeStale removes a dead one without listing it in Removed, so nothing is said, while a dead redit-NAME.sock is still said.

Review: no blockers. Its bug is fixed: two live sockets of one computer's name, which redit-local ssh makes common (two windows inside tmux), would have asked the user to choose between two computers of the same name; connect now keeps the first that passes for each name and closes the others, since the name picks the key. This also changes RD-3.5's behaviour for a computer whose socket is in both socket folders, which was offered twice; TestEditChoosesSameName became TestEditSameComputerTwice, for both the unproven case (inside tmux, the computer named) and the proven one. Should-fixes done: DESIGN's removal rule names both kinds, StaleNotRemoved drops the advice to reconnect for a socket of one connection (pinned), the Found and sayStale comments, and TestEditOnlyDeadConnectionSocket for a dead socket of one connection with no helper. Nice-to-haves: the field is now oneConnection, DESIGN's sentence was split, decision 0003 has an Update pointing to 0008. Left to RD-4.5.3: a core builder for the name, used in these tests, and the 103-byte limit for the longer path. Not done: one line for many sockets of one connection that cannot be removed, since a folder redit cannot change is already a problem said on every run for the fixed socket.

Tested in WSL: SocketName's table and fuzz, sockets, an edit through a socket of one connection with a dead one beside it, the same computer twice, only a dead socket of one connection, and the stale lines. Docs updated: DESIGN, decision 0008 Update, decision 0003 Update. Nothing users see changes until RD-4.5.3, so no changelog line.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit on the server finds sockets made for one connection, redit-NAME.ID.sock, uses them with the computer's key, removes dead ones without a line, and treats several live sockets of one computer as that one computer rather than asking which. Nothing to try until redit-local ssh (RD-4.5.3).
<!-- SECTION:FINAL_SUMMARY:END -->
