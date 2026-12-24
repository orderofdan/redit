---
id: RD-91
title: Check the folder's identity and the replacement's before keeping a copy
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T16:00:17Z'
updated_date: '2026-12-24T19:31:19Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-74's third review. prepareRead's Lstat of the path read follows links in the folders on that path, so someone who can swap a folder above the file for a link between the look and the open, and leave it, passes the check when the file there has one name and the read file's owner; the user is still asked and must press O. Noting the folder's identity at read time and comparing it after the open would close most of that window; openat on each part would close all of it. Separately, prepare reads a replacement and keeps a copy of it before prepareRead decides it leads elsewhere, then removes the copy, which under sudo briefly puts a root-only file's content in the copies folder; prepareExpected already works this way. Checking identity before keepCopy would avoid it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A replacement is checked as soon as it is opened, before it is locked, read or copied, and refused when the folder of the path read is not the one there when redit read the file, tested.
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
Ask about the opened file before lock, read and copy; check the folder's identity noted at read; tests; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
prepare takes accept, asked about f.Stat right after the open and before lockTarget, readRegular and keepCopy, so a file that is not the one wanted is never locked, read or copied, which under sudo could briefly put a root-only file in the copies folder. prepareRead's accept passes the file read and otherwise requires plainReplacementAt: the regular file at the path read, in the folder that was there when redit read the file (Change.Folder, noted in readTarget, which now fails rather than skip the check if that folder cannot be looked at), with one name and the read file's owner. prepareExpected's identity check and the one-name check for a new file that appeared moved into accept too. target's two read fields sit behind one *readAt, nil for a new file, to stay under gocritic's copy limit. Tests: TestWriteAllRefusedBeforeLocking (with and without another program's lock, the copies folder never made), TestWriteAllFolderSwapped (a beforeOpen hook swaps the folder for a link), and the existing write, kept and session tests. Docs: DESIGN.md, SECURITY.md, decision 0004's Update, CHANGELOG. Review: the copy test, the new-file path, the fail-closed folder look, the task numbers in comments, SECURITY.md and a typo were fixed. verify --fast passed on Windows; every remote test passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit checks a file put in place of the one you edit as soon as it opens it, before locking, reading or copying it, and refuses one in a folder that was swapped meanwhile.
<!-- SECTION:FINAL_SUMMARY:END -->
