---
id: RD-2.5.2
title: SSH config and names for setup in core
status: To Do
assignee: []
created_date: '2026-12-19T18:51:20Z'
labels: []
dependencies: []
parent_task_id: RD-2.5
ordinal: 31000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Pure functions: the computer's name from its host name (lower-case letters, digits and hyphens, as SocketName accepts), the RemoteForward line for a server's socket folder, name and port, and adding or replacing redit's own marked Host block in an SSH config's text while leaving every other line as it was.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The computer's name from any host name passes SocketName's rule, and an empty or unusable name gives a fallback.
- [ ] #2 redit's block for a host is added, or replaced when it differs, leaving every other line and the line endings as they were; applying it twice changes nothing.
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
