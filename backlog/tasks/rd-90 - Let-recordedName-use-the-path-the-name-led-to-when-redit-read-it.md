---
id: RD-90
title: Let recordedName use the path the name led to when redit read it
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T15:50:43Z'
updated_date: '2026-12-24T19:31:18Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-74's review: recordedName (internal/remote/record.go) works out the file a link leads to again with EvalSymlinks and SameFile, while Change.Resolved, checked by prepareRead, already holds it. Passing it in would also cover links in a folder on the path, which recordedName's isLink check misses.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 recordedName names the path the name led to when redit read the file, while it is the file opened, so a link to a folder on the path is followed too, tested.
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
Let recordedName use Change.Resolved when it is the file opened; fall back to the old link logic; test; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
recordedName(c, opened) records filepath.Abs(c.Resolved), the path the name led to when redit read the file, while Lstat of it is the file opened (never a link), and otherwise follows the old logic, so a file edited through a link to its folder is recorded by its real path, which R writes into without a link (RD-60's rule). TestRecordedNameThroughAFolderLink. Docs: DESIGN.md (RD-60's paragraph), .claude/rules/safety.md, decision 0004 (Update 2026-12-24, checking a replacement before keeping it), CHANGELOG. Reviewed with RD-91: Lstat rather than Stat was adopted. verify --fast passed on Windows; every remote test passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A write's record names the real file when you edited it through a link to its folder, so a later R puts the original back there without a link.
<!-- SECTION:FINAL_SUMMARY:END -->
