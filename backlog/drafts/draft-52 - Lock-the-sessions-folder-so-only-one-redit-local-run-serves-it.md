---
id: DRAFT-52
title: Lock the sessions folder so only one redit-local run serves it
status: Draft
assignee: []
created_date: '2026-12-24T15:00:56Z'
updated_date: '2026-12-24T15:12:41Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (3.3). redit-local run checks for a run on the port its stop file names, then listens on the port setting; two runs started at the same instant with different port settings could both pass and share the sessions folder and the stop file. An OS lock on a file beside the sessions folder, held while the run lasts, would close it.
<!-- SECTION:DESCRIPTION:END -->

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
From RD-73's review: the hourly sweep can read a folder older than 14 days just before redit-local sessions open writes its reopen time, then remove it while the editor starts on its copies; and if the sweep removes it first, open says it could not write in the folder, which is wrong for a folder that is gone. A lock on the sessions folder held by both would close it; meanwhile a folder gone at reopen should be said as gone.
<!-- SECTION:NOTES:END -->
