---
id: RD-70
title: List, reopen and clean kept sessions with redit-local sessions
status: To Do
assignee: []
created_date: '2026-12-24T06:07:55Z'
labels: []
dependencies: []
ordinal: 103000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's choice, 2026-12-24, from the outside review of 2026-12-23. Kept session folders (after a cancel, a failure or a dropped connection) are only reachable by browsing the sessions folder. Add redit-local sessions to list them, one per line, newest first, with each file's name, server and when it began; a way to open a kept session's copies in the editor again; and a way to remove one or all, asking first. Wording for a screen reader, as the other commands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit-local sessions lists kept sessions, one per line, newest first, with each file's name, server and time, tested.
- [ ] #2 A kept session's copies can be opened again in the chosen editor, and one or all can be removed after a question, tested without a real editor.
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
