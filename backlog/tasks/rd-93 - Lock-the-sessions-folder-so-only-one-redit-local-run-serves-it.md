---
id: RD-93
title: Lock the sessions folder so only one redit-local run serves it
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T15:00:56Z'
updated_date: '2026-12-24T20:00:24Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (3.3). redit-local run checks for a run on the port its stop file names, then listens on the port setting; two runs started at the same instant with different port settings could both pass and share the sessions folder and the stop file. An OS lock on a file beside the sessions folder, held while the run lasts, would close it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local run holds a lock in the sessions folder while it runs, and a second run that finds it held stops before touching the folder, saying so, tested.
- [x] #2 The removal of old folders and redit-local sessions open take a second lock, so the hourly look cannot remove a session while it is opened again, and open says a session that is gone, tested.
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
A lock file per role in the sessions folder: .run.lock held by redit-local run, .change.lock held by the removal of old folders and by sessions open and remove; per-system file locks; messages; tests; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From RD-73's review: the hourly sweep can read a folder older than 14 days just before redit-local sessions open writes its reopen time, then remove it while the editor starts on its copies; and if the sweep removes it first, open says it could not write in the folder, which is wrong for a folder that is gone. A lock on the sessions folder held by both would close it; meanwhile a folder gone at reopen should be said as gone.

lockSessions(root, name, wait) makes the sessions folder and opens a lock file in it, private (createPrivate with read and write access on Windows, which LockFileEx needs; O_RDWR 0600 elsewhere), and takes an exclusive lock (LockFileEx; flock read through the new internal/locks package, which internal/remote's lockResult now also uses, so both programs read flock errors alike). A lock held, or maybe held, is errLockHeld; a file system without locks runs without one, as before; another failure is a lockError, said as SessionsLockFailed naming the file. Release unlocks explicitly before closing, as Windows may keep a lock for a moment after a close. listenAlone takes .run.lock without waiting after Listen (HelperFolderTaken when held). RemoveOld takes .change.lock only when a folder is old by its name, and checks the reopen time again under it; sessions open (reopen) and remove and remove all take it too, and open says SessionGone for a folder removed after the list was read. Lock files are regular files, which sessionFolders, doctor and the sessions list ignore. Tests: TestLockSessions and TestRemoveOldWaitsForReopen (folderlock_test.go), TestRunFolderTaken, TestSessionsOpenGone, TestRemoveOld (the lock file, and nothing made for a missing folder), TestClassify (internal/locks), the pinned lines. Docs: DESIGN.md (the run, sessions open, the package list), .claude/rules/safety.md, CHANGELOG. Review: the lock failure's message, the no-locks and maybe-held cases, the shared classification, the explicit unlock, the locked removals, SessionGone's wording and the tests were fixed. verify --fast passed on Windows; every test passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Only one redit-local run serves the sessions folder, even two started at the same moment, and redit-local sessions open and remove no longer race the hourly removal of old sessions.
<!-- SECTION:FINAL_SUMMARY:END -->
