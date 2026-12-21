---
id: RD-4.3
title: Start the helper at login
status: To Do
assignee: []
created_date: '2026-12-21T01:43:12Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4
ordinal: 57000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local run starts when the owner logs in, on Windows, macOS and Linux, set up and removed by a redit-local command, so the owner never keeps a window open for it. Where its lines go and how the owner hears them is a design question for the owner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A redit-local command sets the helper to start at login and another removes it, on each OS, and the owner can hear the helper's lines.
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
