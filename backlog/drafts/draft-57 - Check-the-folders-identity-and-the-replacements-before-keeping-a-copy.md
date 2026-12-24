---
id: DRAFT-57
title: Check the folder's identity and the replacement's before keeping a copy
status: Draft
assignee: []
created_date: '2026-12-24T16:00:17Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-74's third review. prepareRead's Lstat of the path read follows links in the folders on that path, so someone who can swap a folder above the file for a link between the look and the open, and leave it, passes the check when the file there has one name and the read file's owner; the user is still asked and must press O. Noting the folder's identity at read time and comparing it after the open would close most of that window; openat on each part would close all of it. Separately, prepare reads a replacement and keeps a copy of it before prepareRead decides it leads elsewhere, then removes the copy, which under sudo briefly puts a root-only file's content in the copies folder; prepareExpected already works this way. Checking identity before keepCopy would avoid it.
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
