---
id: RD-23
title: Name an editor_command of open -a APP after the app in messages
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T02:03:43Z'
updated_date: '2026-12-22T03:21:04Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-18: an editor_command of ['open', '-a', 'TextEdit'] is named open in lines such as Opened, since the program is open; name it after the app instead.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An editor_command of open -a APP is named after the app, such as TextEdit, in redit-local's and redit's lines.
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

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
core.OpenAppName reads open -a APP, by name or path with or without .app; ChosenEditor uses it for Display; tests in core and for ChosenEditor.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. core.OpenAppName reads open -a APP (open by name or path; the app by name or path, a trailing slash and .app in any case dropped; nothing after --args, which is the app's own; no name that starts with a dash) and ChosenEditor names the editor after it, so Opened, doctor, problem lines and redit's own line say TextEdit. Review: its bug fixed: redit-local editor's Choose line named the command a second way and still said open; it now uses ChosenEditor's name, with a test; nice-to-haves done: --args, the .app case, a dash. Docs: SETTINGS (how messages name the editor), CHANGELOG. Tests: TestOpenAppName, TestChosenEditor and the editor list case; verify passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
An editor_command of open -a APP is named after the app, such as TextEdit, in every line.
<!-- SECTION:FINAL_SUMMARY:END -->
