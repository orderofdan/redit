---
id: RD-101
title: servers remove refuses while a setup of the same server runs
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T02:45:29Z'
updated_date: '2026-12-25T04:20:42Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-100's review. redit-local servers remove HOST did not take the setup lock, so it could remove the key a running setup for that server had kept and was about to install, leaving the server set up with a key the helper no longer has. The owner chose (2026-12-24) that remove refuses, removing nothing, while a setup for that server holds the lock, and holds the lock itself from its question until the keys are removed, so a setup started meanwhile waits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local servers remove HOST refuses, asking nothing and removing nothing, while a setup for that server, in any letter case, holds the setup lock, and says so with what to do.
- [x] #2 While servers remove asks and removes, it holds the server's setup lock, so a setup for that server started meanwhile waits until it ends.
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
1. servers_cmd.go: remove takes lockAt(setupLockFile(folder, host), false) before asking; held, it says ServerSetupRunning; other failures ServerLockFailed; released after the removal.
2. output: ServerSetupRunning, ServerLockFailed, sharing the still-opens phrase with ServerKeyNotRemoved.
3. Tests: refused while held, in any letter case, with nothing removed; a setup started while remove asks waits; the lines pinned.
4. Docs: DESIGN, SECURITY, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-24: the owner chose that servers remove refuses rather than waits. remove takes the server's setup lock (setupLockFile, RD-100) without waiting before its question and holds it until the keys are removed; held, it asks nothing, removes nothing and says ServerLockHeld; another lock failure says ServerLockFailed. lockCause, shared by setup and remove, unwraps a lockError for lines that name the file. Review (code-reviewer): since remove now holds the lock too, SetupWaiting and the refusal named only a setup; both now say a redit-local setup or servers remove for the server is running (lockHolders), and the refusal says how to end it. The next steps for a lock that cannot be taken and for running remove again are shared (lockNotTaken, removeAgain). TestServersRemoveHoldsTheLock now runs a setup for WEB1 while remove asks and checks that it waits and says so; TestServersRemoveLockFails checks nothing was asked or removed, and shares blockLockFile with TestSetupLockFails. Skipped, with the reason in a comment: listing the keys again after the lock, since a setup keeps its key only before installing it over ssh, so none can keep one and end between the listing and the lock. The changelog's servers entry now says remove refuses during a setup, rather than a third entry. Docs updated: docs/DESIGN.md, SECURITY.md, CHANGELOG.md; README.md and .claude/rules/safety.md checked and still true. Tests: TestServersRemoveRefusedDuringSetup, TestServersRemoveHoldsTheLock, TestServersRemoveLockFails, and the pinned lines. verify passed and every test passed in WSL. Manual check for the owner: run redit-local setup HOST in one terminal, and redit-local servers remove HOST in another while it runs.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local servers remove HOST now refuses, asking nothing and removing nothing, while a redit-local setup for that server runs, and says how to go on; while remove asks and removes, a setup started for that server waits. To try: start redit-local setup HOST in one terminal, then run redit-local servers remove HOST in another.
<!-- SECTION:FINAL_SUMMARY:END -->
