---
id: RD-3.2
title: 'redit: check that the file on the server did not change before writing'
status: To Do
assignee: []
created_date: '2026-12-20T18:45:42Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 47000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Before writing, redit checks that the file still has the content it sent. When it does not, redit never overwrites silently: it asks the user (.claude/rules/safety.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 When the file on the server changed after it was sent, redit does not write it without asking, and the user's edited copy is kept.
- [ ] #2 When the file did not change, the write goes ahead as before.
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
