---
id: RD-3.7
title: End-to-end tests for git, crontab, systemctl edit and visudo as callers
status: To Do
assignee: []
created_date: '2026-12-20T18:45:45Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 52000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Test redit as the editor of the programs that call it, as far as WSL and CI allow without root or changing system configuration; list what only the owner can check.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Each caller that can run unprivileged in the tests edits through redit end to end; the rest are in the notes as manual checks with exact steps.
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
