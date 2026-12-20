---
id: RD-2.7
title: The owner's first edit
status: To Do
assignee: []
created_date: '2026-12-19T01:55:17Z'
updated_date: '2026-12-20T01:39:55Z'
labels:
  - docs
milestone: m-1
dependencies: []
parent_task_id: RD-2
ordinal: 16000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner installs redit with setup, then edits a file they own and a root-owned file through sudoedit on one of their Linux servers, from Windows with Notepad++, and reports how it sounded with NVDA.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner edited and saved a file they own.
- [ ] #2 The owner edited a root-owned file through sudoedit.
- [ ] #3 The owner's notes on wording are turned into tasks or fixes.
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
2026-12-19: the owner found that the README's step 2 did not say the settings folder and file must be made by hand; %APPDATA%\redit did not exist. README (Trying it) and docs/SETTINGS.md now say so and give the PowerShell commands for Notepad++.
<!-- SECTION:NOTES:END -->
