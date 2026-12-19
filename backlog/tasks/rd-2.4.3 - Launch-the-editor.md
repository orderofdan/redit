---
id: RD-2.4.3
title: Launch the editor
status: To Do
assignee: []
created_date: '2026-12-19T16:59:01Z'
labels:
  - local
milestone: m-1
dependencies: []
parent_task_id: RD-2.4
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/local starts the configured editor with its exact command and the file's real path, never by file type, and says which editor opened the file. Tests use the test binary as a fake editor; no test opens a window.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The editor is launched with its exact configured command and the file's real path, never by file type.
- [ ] #2 An editor that cannot be started gives an error that names it and what to change in the settings.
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
