---
id: RD-82
title: Tell apart an open ~/.redit and an open keys folder in setup's lines
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T04:05:35Z'
updated_date: '2026-12-24T18:16:19Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-65.4's review. The probe's DirOpen covers both ~/.redit not private and the keys folder not private inside a private ~/.redit, but KeyDirOpen and StartupDirOpen both say ~/.redit stays open, which is wrong for the second layout. Split the probe's state, or word both lines to cover either folder.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 KeyDirOpen and StartupDirOpen name ~/.redit or its keys folder, so both layouts the probe reports as open are worded right, pinned by tests.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
KeyDirOpen and StartupDirOpen now say '~/.redit or its keys folder' and 'make them readable only by you', matching ChangePrivateDir, so both layouts the probe calls open are worded right. Docs: DESIGN.md (the KeyDirOpen quote and the startup paragraph), CHANGELOG. Reviewed with RD-83; the stale DESIGN quote it found was fixed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
setup's lines about an open ~/.redit now also cover its keys folder.
<!-- SECTION:FINAL_SUMMARY:END -->
