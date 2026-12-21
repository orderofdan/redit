---
id: RD-4.5.3
title: redit-local ssh HOST runs ssh with a socket of its own for the connection
status: To Do
assignee: []
created_date: '2026-12-21T22:36:56Z'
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
- [ ] #1 redit-local ssh HOST connects with a socket name unique to the connection, makes no fixed forward, and redit on the server opens files through it; a host without setup's Match block is refused with what to run.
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
