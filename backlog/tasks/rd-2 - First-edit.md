---
id: RD-2
title: First edit
status: Done
assignee: []
created_date: '2026-12-19T01:54:48Z'
updated_date: '2026-12-20T03:42:22Z'
labels:
  - core
milestone: m-1
dependencies: []
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Everything needed for the owner to edit one file on a Linux server from Windows with Notepad++, as described in docs/DESIGN.md, ending with the owner's own test.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-19: all eight subtasks are done. The milestone's done criterion in docs/DESIGN.md is met: the owner edited a file they own and a root-owned file through sudoedit, from Windows with Notepad++, on one of their Linux servers (RD-2.7). Each Definition of Done item was met in the subtasks that changed code, and verify and CI last passed on b72a1d9.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
M1, the first edit, is done: redit, redit-local run, redit-local setup and redit-local editor work together, the end-to-end tests pass through a real sshd, and the owner edited files on a real server from Windows with Notepad++ and NVDA.
<!-- SECTION:FINAL_SUMMARY:END -->
