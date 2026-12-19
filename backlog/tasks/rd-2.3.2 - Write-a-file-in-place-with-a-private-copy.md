---
id: RD-2.3.2
title: Write a file in place with a private copy
status: To Do
assignee: []
created_date: '2026-12-19T15:19:28Z'
labels:
  - remote
milestone: m-1
dependencies: []
parent_task_id: RD-2.3
ordinal: 21000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/remote writes an applied change in place (truncate, write, sync), after keeping a private copy of the original in redit's own folder, readable only by the user, and deletes the copy once the write has finished (decision 0004, .claude/rules/safety.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 An applied change is written in place, keeping the file's inode, mode and owner.
- [ ] #2 The private copy is made before the file is truncated, is readable only by the user, and is deleted after a finished write; after a failed write it is kept and the message names it.
- [ ] #3 A file the user cannot write gets a message naming sudoedit, and is not touched.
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
