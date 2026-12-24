---
id: DRAFT-55
title: Check whether overlayfs copy-up changes a file's inode
status: Draft
assignee: []
created_date: '2026-12-24T15:50:43Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-74's review, suspected: redit now compares the file it read with the file it opens for writing by device and inode. readOriginal reads a file without copying it up from an overlay's lower layer, while prepare opens it read-write, which copies it up. If st_dev or st_ino changes then, as may happen on an overlay whose layers are on different file systems without xino, every first apply of a file from a container image is asked about as replaced. Check in WSL in a user-namespace overlay (unshare -rm, kernel 5.11 or later) and record it in docs/research; if it changes, compare in a way that survives copy-up.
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
