---
id: RD-2.3.3
title: The terminal prompt
status: To Do
assignee: []
created_date: '2026-12-19T15:19:29Z'
labels:
  - remote
milestone: m-1
dependencies: []
parent_task_id: RD-2.3
ordinal: 22000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit asks on /dev/tty in raw mode: Enter applies, C, Escape or Ctrl+C cancel, and the terminal's mode is restored on every exit path. SIGHUP, SIGTERM and SIGINT count as cancel. Output goes to /dev/tty and errors to stderr, never stdout. Tested through a pseudo-terminal in WSL and CI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Enter applies and C, Escape or Ctrl+C cancel, and the terminal mode is restored on every exit path.
- [ ] #2 SIGHUP, SIGTERM and SIGINT during the prompt cancel, restore the terminal and exit 1.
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
