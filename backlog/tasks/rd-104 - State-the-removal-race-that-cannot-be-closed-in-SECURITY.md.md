---
id: RD-104
title: State the removal race that cannot be closed in SECURITY.md
status: To Do
assignee: []
created_date: '2026-12-25T04:32:19Z'
labels: []
dependencies: []
ordinal: 116000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From an outside review (2026-12-24, finding 3). Removing a file redit made, after a failed write or at R after a crash, checks through the folder opened once that the name still leads to the file redit made, then removes the name; a program that can write that folder can put another file there in between, and that file is removed. No portable call makes the check and the removal one step. Only a program that could delete the file itself can do it, so SECURITY.md states the limit rather than the code change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 SECURITY.md says that a program able to write the folder can, in the moment between redit's check and its removal, have its own file removed in place of the one redit made.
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
