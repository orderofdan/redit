---
id: RD-4.3
title: Start the helper at login
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T01:43:12Z'
updated_date: '2026-12-21T21:04:35Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4
ordinal: 57000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local run starts when the owner logs in, on Windows, macOS and Linux, set up and removed by a redit-local command, so the owner never keeps a window open for it. Where its lines go and how the owner hears them is a design question for the owner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A redit-local command sets the helper to start at login and another removes it, on each OS, and the owner can hear the helper's lines.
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
2026-12-20, owner: all three ways are to be supported as a setting: a minimized window, hidden with a log, and hidden with notifications; problems should always come through each system's native notifications. Broken into RD-4.3.1 to RD-4.3.3 after research (docs/research/login-and-notifications.md).

Done through its subtasks: login on and off on every system (RD-4.3.1), the helper's log and redit-local log (RD-4.3.2), problems as each system's notifications (RD-4.3.3), and redit-local stop (RD-4.3.4). The owner hears the helper's lines through the log, the notifications, and in the window way its own window.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The helper starts at login on Windows, macOS and Linux through redit-local login on, hidden or in a window; its lines go to a log that redit-local log says and its problems come as the system's notifications; redit-local stop stops it. Manual checks on real logins remain for the owner, listed in the subtasks.
<!-- SECTION:FINAL_SUMMARY:END -->
