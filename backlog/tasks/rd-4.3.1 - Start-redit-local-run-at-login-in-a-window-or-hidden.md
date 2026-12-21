---
id: RD-4.3.1
title: Start redit-local run at login, in a window or hidden
status: To Do
assignee: []
created_date: '2026-12-21T03:26:05Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3
ordinal: 60000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local login on and off set the helper to start when the owner logs in, on Windows, macOS and Linux, in a minimized window or hidden, as a setting chooses (owner, 2026-12-20). Research first: docs/research/login-and-notifications.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit-local login on makes redit-local run start at login in the way the settings choose, window or hidden, and redit-local login off removes it, on each OS.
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
