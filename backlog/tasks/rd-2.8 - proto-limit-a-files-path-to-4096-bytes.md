---
id: RD-2.8
title: 'proto: limit a file''s path to 4096 bytes'
status: To Do
assignee: []
created_date: '2026-12-19T17:29:21Z'
labels: []
dependencies: []
parent_task_id: RD-2
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-2.4.2 review: checkFiles limits content but not the length of a file's path, so a path of many megabytes passes until the frame limit. SafeName cuts names in one pass, so this is not a hang, but nothing longer than PATH_MAX can be a real server path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A file whose path is longer than 4096 bytes, the Linux PATH_MAX, is refused by the protocol's checks with a plain message, and a test covers it.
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
