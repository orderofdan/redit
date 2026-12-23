---
id: RD-4.7
title: One sshd drop-in per user for StreamLocalBindUnlink on shared servers
status: To Do
assignee: []
created_date: '2026-12-23T01:05:21Z'
labels: []
dependencies: []
parent_task_id: RD-4
ordinal: 80000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner, 2026-12-22: on a server several people use, setup's single /etc/ssh/sshd_config.d/90-redit.conf holds one user's Match block, so for a second user the probe sees it and never offers the change, doctor says it is there, and the script would say overridden. Each user gets a file of their own, named for the user, and the probe and doctor look at that user's file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 On a server where another user already has setup's drop-in, setup offers and makes the change for this user in a file of their own, and doctor reports this user's file; the user's earlier drop-in at 90-redit.conf, from before, is still recognised.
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
