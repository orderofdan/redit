---
id: RD-30
title: A line of its own for a path whose folder is a file
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T08:25:13Z'
updated_date: '2026-12-22T08:49:43Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-29: redit /etc/hosts/x gives ENOTDIR, which reaches the generic problem line; say that the parent is a file, not a folder.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A path in which a part before the file's name is a file, such as /etc/hosts/x, is refused with a line that names that part.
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
FileProblem maps ENOTDIR to output.ParentNotFolder(file, part), where part is the first part of the path, as typed, that exists and is not a folder; the general line when none is found; pinned lines and tests.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. FileProblem gives ENOTDIR its own line, ParentNotFolder, naming the part of the path that is a file: notFolderIn walks the path as typed from the top, as the system does, so /etc/hosts/../x names /etc/hosts, and gives nothing when no such part is found by now, which keeps the general line rather than naming a folder as a file. The same line serves the write, when a new file's folder was replaced by a file, with the edited copy kept. Review: its bug fixed, the first walk used filepath.Dir, which cleans .. away and named /etc for /etc/hosts/../x, and fell back to naming the file's folder; should-fixes done: a write-time test with its own file rather than the real /etc/hosts, the changelog line, these notes. A trailing slash, redit /etc/hosts/, now says /etc/hosts is a file, not a folder, so /etc/hosts/ cannot be in it, pinned as a deliberate choice. Not done: newFileProblem's race case where the folder became a file between two looks still gives the general line, harmless; a broken link as a path part is DRAFT-33. Docs: DESIGN, CHANGELOG. Tests: output pin; refused-files cases for /x/y, /../x and a trailing slash in WSL; WriteProblem on Windows and Linux; verify passed.

Correction: the draft for a broken link as a path part is DRAFT-32; Backlog.md gave it the number the promoted draft had freed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A path in which a part is a file, such as /etc/hosts/x, is refused with a line that names that part.
<!-- SECTION:FINAL_SUMMARY:END -->
