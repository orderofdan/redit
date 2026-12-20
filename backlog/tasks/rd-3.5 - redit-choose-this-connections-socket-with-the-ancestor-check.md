---
id: RD-3.5
title: 'redit: choose this connection''s socket with the ancestor check'
status: To Do
assignee: []
created_date: '2026-12-20T18:45:44Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 50000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When several sockets lead to helpers, redit prefers the one whose listening sshd is one of its own ancestors, found through SO_PEERCRED and /proc. Inside tmux, where that link is lost, it uses the live socket that passes the handshake, and asks when more than one does (docs/research/ssh-socket-forwarding.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 With several live sockets, redit uses the one whose listening process is its ancestor.
- [ ] #2 When none is an ancestor and more than one helper answers, redit asks which computer to use, each choice on its own line with its number first.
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
