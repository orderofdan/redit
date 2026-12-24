---
id: DRAFT-59
title: Name the file by its display name in a failed write's problem lines
status: Draft
assignee: []
created_date: '2026-12-24T17:50:12Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-80's review. notWrittenEnd builds the problem lines after a session's write fails with WriteProblem(batch.File, ...), the full path, or under sudoedit and crontab the caller's temporary copy, while the Saved, Waiting and Opened lines use the target's display name. A lock that lasts says Waiting: ... hosts and then Problem: ... /etc/hosts. Use the display name, keeping the full path where a command to copy a file back needs it.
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
