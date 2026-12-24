---
id: RD-86
title: Retry removing the stop file on a Windows sharing violation at start
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T09:16:22Z'
updated_date: '2026-12-24T19:52:46Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-72 review, suspected: on Windows, redit-local run removes the old redit-local.stop before writing a new one, and the removal fails if redit-local stop or a second run holds the file open at that instant, as Go opens files without FILE_SHARE_DELETE. The run then says the stop file was not written and cannot be stopped with redit-local stop. A short retry on ERROR_SHARING_VIOLATION would close it; needs a test that holds the file open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local run replaces a stop file another process holds open for a moment at its start, trying again for up to a second on Windows, tested.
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
removeOldStopFile retries os.Remove for up to stopFileWait (1 second), every stopFileWait/50, while removePassing says the failure is ERROR_SHARING_VIOLATION (Windows; false elsewhere), which is what os.Remove gives for a file another process opened, since Go opens files without FILE_SHARE_DELETE. Run's start can wait up to a second only while another process holds the file. TestStopFileHeldAtStart, in a synctest bubble, holds the file for a fifth of the wait (replaced) and for twice it (on Windows said as not written after the wait; elsewhere removed at once), with openFilesRefuseRemoval per system in the private test files. Docs: DESIGN.md (redit-local stop), CHANGELOG. Review: no bugs; the longer hold, the unused wait and the changelog wording were fixed. verify --fast passed on Windows, where the test exercises the retry.

Follow-up: TestStopFileHeldAtStart failed on Linux and macOS in CI, where the old stop file is removed at once: the goroutine that closes the held file was still sleeping when the test body ended, and synctest refuses a bubble whose goroutines outlive it. The test now waits for that goroutine. Windows, where the retry runs, passed all along; the fault was missed because the test was run only on Windows before the commit.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
On Windows, redit-local run waits up to a second for redit-local stop or another run to let go of the old stop file at its start, rather than failing to write its own.
<!-- SECTION:FINAL_SUMMARY:END -->
