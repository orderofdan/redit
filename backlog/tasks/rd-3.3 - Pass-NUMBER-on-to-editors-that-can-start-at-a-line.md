---
id: RD-3.3
title: Pass +NUMBER on to editors that can start at a line
status: To Do
assignee: []
created_date: '2026-12-20T18:45:43Z'
labels:
  - local
dependencies: []
parent_task_id: RD-3
ordinal: 48000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit already sends the line to start on. The helper passes it to editors whose rule knows how, such as Notepad++ with -nNUMBER, and ignores it for the rest.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 An editor rule with a line option gets the line from redit's +NUMBER; an editor without one is started as before.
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
