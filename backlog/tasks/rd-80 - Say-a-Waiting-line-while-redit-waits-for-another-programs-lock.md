---
id: RD-80
title: Say a Waiting line while redit waits for another program's lock
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T01:45:43Z'
updated_date: '2026-12-24T17:50:18Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-62's review. After Enter, redit may wait up to five seconds for another program's lock on a file it writes, silently; a screen reader user hears nothing. Say one line, such as 'Waiting: another program holds a lock on nginx.conf.', after the first try that finds a lock, pinned by a test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A session that finds a file locked says one Waiting line before it waits, pinned by a test.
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
WriteAll takes a waiting callback, said once on the first lock found; session and restore say output.Waiting; tests; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
WriteAll gained a fourth argument, waiting func(file string); prepareAll calls it once, at the first try that finds a lock (also a lock SMB reports as refused, which counts as held while waiting), and not when a signal is already stopping the write. The session says waitingLine(t.name), the display name; R's restore says it with the full path, as its other lines do. Every other WriteAll call, mostly tests, got nil through gofmt -r. Waiting is a new status word, added to the output test's list. Tests: TestWriteAllWaitsForALock (told once), TestEditWaitsForALock, TestEditRestoreWaitsForALock, TestNoWaitingWhenStopped, and the pinned line. Docs: DESIGN.md (the lock paragraph), CHANGELOG. Review: 'up to 5 seconds', the stop check, the shared waitingLine and the restore test were added; that a lasting lock's problem line names the full path while Waiting names the display name predates this and became DRAFT-59. verify --fast passed on Windows; the remote tests passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit now says 'Waiting: another program holds a lock on nginx.conf ...; redit tries again for up to 5 seconds.' instead of waiting silently. Try it by holding a lock on a file with flock in one SSH session while applying an edit to it in another.
<!-- SECTION:FINAL_SUMMARY:END -->
