---
id: DRAFT-21
title: redit-local ssh ends its ssh when it is killed itself
status: Draft
assignee: []
created_date: '2026-12-22T00:20:17Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On Windows, killing redit-local.exe during redit-local ssh (Task Manager, a timeout) leaves its ssh.exe running with the session open, found in the live check of RD-4.5.3. A job object with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE, or the equivalent on Unix (Pdeathsig on Linux), would end ssh with it. Closing the console already ends both.
<!-- SECTION:DESCRIPTION:END -->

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
