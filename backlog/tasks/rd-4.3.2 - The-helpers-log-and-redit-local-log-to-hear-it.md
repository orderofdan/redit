---
id: RD-4.3.2
title: The helper's log, and redit-local log to hear it
status: To Do
assignee: []
created_date: '2026-12-21T03:26:05Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3
ordinal: 61000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The helper writes its lines to a log file in its state folder, so a hidden helper can be heard; redit-local log says the latest lines (owner, 2026-12-20).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The helper's lines also go to a log file that does not grow without end, and redit-local log says the latest of them.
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
