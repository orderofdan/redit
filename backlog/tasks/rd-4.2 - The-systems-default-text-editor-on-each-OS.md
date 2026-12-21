---
id: RD-4.2
title: The system's default text editor on each OS
status: To Do
assignee: []
created_date: '2026-12-21T01:43:12Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4
ordinal: 56000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From M3 the default is the system's own text editor: on Windows the program the shell names for .txt files (AssocQueryString), on macOS TextEdit through open, on Linux the desktop's default for text/plain. The first session says which editor was chosen and how to change it. TextEdit's first use warns once about smart quotes (DESIGN).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 With no editor chosen, redit-local uses the system's text editor where it can find one, and says which and how to change it.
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
