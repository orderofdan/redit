---
id: RD-4.3.1
title: Start redit-local run at login, in a window or hidden
status: Done
assignee: []
created_date: '2026-12-21T03:26:05Z'
updated_date: '2026-12-21T21:04:35Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3
ordinal: 60000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local login on and off set the helper to start when the owner logs in, on Windows, macOS and Linux, in a minimized window or hidden, as a setting chooses (owner, 2026-12-20). Research first: docs/research/login-and-notifications.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local login on makes redit-local run start at login in the way the settings choose, window or hidden, and redit-local login off removes it, on each OS.
<!-- AC:END -->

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
Done through its four subtasks: RD-4.3.1.1 (no console window at login on Windows), RD-4.3.1.2 (Windows, the Run key, decision 0011), RD-4.3.1.3 (macOS, a LaunchAgent, decision 0012) and RD-4.3.1.4 (Linux, an XDG autostart entry, decision 0013). Each subtask has its tests, docs, review and manual checks for the owner in its notes.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local login on and off set redit-local run to start at login on Windows, macOS and Linux, hidden or in a window as the login setting says; see the subtasks for how each system does it and what the owner still checks by hand.
<!-- SECTION:FINAL_SUMMARY:END -->
