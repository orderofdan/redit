---
id: RD-5.3
title: Install instructions for released programs
status: To Do
assignee: []
created_date: '2026-12-22T20:45:37Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 75000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
README: download the right redit-local for each system, check it against SHA256SUMS, get past macOS's quarantine and Windows SmartScreen for unsigned programs (curl avoids the quarantine), put it on PATH, then redit-local setup HOST. Written for a screen reader user.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The README gives the exact commands to download, check and install a release on Windows, macOS and Linux, including the unsigned-program warnings.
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
