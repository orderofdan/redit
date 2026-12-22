---
id: RD-4
title: Comfort
status: Done
assignee: []
created_date: '2026-12-19T01:54:53Z'
updated_date: '2026-12-22T20:39:44Z'
labels:
  - local
milestone: m-3
dependencies: []
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Wait mode for editors that support it, the default editor on each OS, the helper starting at login on Windows, macOS and Linux, the StreamLocalBindUnlink offer in setup, and redit-local ssh for servers that cannot be changed. Break into subtasks before starting.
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
Closed 2026-12-22 with the owner's go-ahead: every subtask is done (RD-4.1, RD-4.2, RD-4.3 with its subtasks, RD-4.5), and the StreamLocalBindUnlink offer in the description stays a draft, DRAFT-23, by the owner's choice. Each subtask was verified, reviewed and documented in its own notes; this closing changes only CLAUDE.md's status and DESIGN's milestone line.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
M3 is done: wait mode, the system's default editor, the helper's log, notifications, starting at login on each system, redit-local stop and redit-local ssh. The StreamLocalBindUnlink offer stays a draft.
<!-- SECTION:FINAL_SUMMARY:END -->
