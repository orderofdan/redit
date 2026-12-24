---
id: RD-97
title: Name the file by its display name in a failed write's problem lines
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T17:50:12Z'
updated_date: '2026-12-24T21:28:36Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-80's review. notWrittenEnd builds the problem lines after a session's write fails with WriteProblem(batch.File, ...), the full path, or under sudoedit and crontab the caller's temporary copy, while the Saved, Waiting and Opened lines use the target's display name. A lock that lasts says Waiting: ... hosts and then Problem: ... /etc/hosts. Use the display name, keeping the full path where a command to copy a file back needs it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A failed write's problem line that only names the file says it by the session's name for it, as Saved and Waiting do; one that gives a command or a place to look keeps the path, tested.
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
WriteProblem takes the session's name for the file (nameIn, which sayWaiting now shares) beside its path. Lines that only name the file say the name: CreateUndone, WriteUndone, CopyFailed, Busy, and an error with no line of its own (fileProblemAs's last case, where FileProblem says the path's base). Lines that give a command or a place to look keep the path: NotMade, WriteFailed, MissingFolder, LinkAppeared, LockFailed, LeadsElsewhere; so do lines about the state of the file at its path, missing, a folder, special, read-only, not writable, which under sudoedit and crontab is the copy's state. The lines for files not put back (NotMade, ChangedMeanwhile, NotPutBack) give commands and keep their paths. Tests: TestWriteProblemNames (every kind, with a distinct copy path and name), TestWriteProblem and session_test's notWrittenEnd now passing the name as a session does. Docs: DESIGN.md (the lock paragraph and the callers' copies), nameFiles' comment, CHANGELOG. Review: no bugs; the unnamed-error case, two stale descriptions, the shared lookup, the tests and the changelog wording were fixed. verify passed on Windows; every test passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When a write fails, redit names the file as it does in its other lines, not by the temporary copy sudoedit or crontab gave it, except where the line gives a command or a place to look.
<!-- SECTION:FINAL_SUMMARY:END -->
