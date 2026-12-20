---
id: RD-3.4
title: 'redit: remove stale sockets and say to reconnect'
status: To Do
assignee: []
created_date: '2026-12-20T18:45:43Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 49000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Released sshd versions leave the socket file behind, and the next connection's forward then fails. A socket that refuses the connection has no listener: redit deletes it, only when it is a socket of the user's in redit's folders, and tells the user to reconnect when no other socket answered.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A redit socket that refuses connections is deleted, and when no helper answered, the message says it was stale and to reconnect.
- [ ] #2 A socket that accepts, a file that is not a socket, and anything outside redit's socket folders are never deleted.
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
