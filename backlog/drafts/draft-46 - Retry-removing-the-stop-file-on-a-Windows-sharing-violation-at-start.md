---
id: DRAFT-46
title: Retry removing the stop file on a Windows sharing violation at start
status: Draft
assignee: []
created_date: '2026-12-24T09:16:22Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-72 review, suspected: on Windows, redit-local run removes the old redit-local.stop before writing a new one, and the removal fails if redit-local stop or a second run holds the file open at that instant, as Go opens files without FILE_SHARE_DELETE. The run then says the stop file was not written and cannot be stopped with redit-local stop. A short retry on ERROR_SHARING_VIOLATION would close it; needs a test that holds the file open.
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
