---
id: RD-4.3.1.2
title: redit-local login on and off on Windows, hidden or in a minimized window
status: To Do
assignee: []
created_date: '2026-12-21T10:36:06Z'
updated_date: '2026-12-21T10:53:42Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3.1
ordinal: 64000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The setting login takes hidden (the default, owner 2026-12-21) or window. redit-local login on writes the Run value under HKCU so redit-local run starts at login, and login off removes it. Started at login with login = window, the helper opens its own console minimized without taking focus (AllocConsoleWithOptions); hidden, it opens none.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit-local login on makes redit-local run start at login on Windows, hidden or in a minimized window as login says, and redit-local login off removes it.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Manual check for the owner, from RD-4.3.1.1: after redit-local login on, sign out and in again; no window appears; dist\redit-local.exe log says Ready with the time of the login; edit a file from a server, and Notepad++ comes to the front, or its taskbar button flashes, which is then a problem to fix.
<!-- SECTION:NOTES:END -->
