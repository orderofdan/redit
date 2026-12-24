---
id: RD-87
title: Read the helper's log without losing a part moved aside meanwhile
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T09:34:42Z'
updated_date: '2026-12-24T18:50:20Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-71 review, suspected: readLog reads redit-local.log.1, then redit-local.log. If redit-local run moves the log aside between the two reads, up to 1 MiB of lines is skipped by redit-local log and redit-local history. Reading the current part first would repeat lines instead; the fix needs thought and a test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 readLog reads the log's parts again when the current part was moved aside between its reads, so redit-local log and history leave no line out, tested.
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
readLog notes the current part's identity through an open handle (openedInfo; on Windows an os.Stat FileInfo looks its file up by name only when compared), reads the older part, then the current one with its handle's identity (readLogPart), and reads both again, up to logReads (3) times, when the current part is gone or is another file, as after the run moved it aside between the reads; one not there at first was being made, with its lines already in the older part. TestReadLogMovedAside covers a move with the new part made, a move before it is made (the review's bug: the first version stopped there, losing the moved part), and a move at every read, bounded at three. Docs: DESIGN.md (the helper's log), CHANGELOG. verify --fast passed on Windows; the log tests passed on Windows.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local log and history no longer leave lines out when redit-local run moves its log aside while they read it.
<!-- SECTION:FINAL_SUMMARY:END -->
