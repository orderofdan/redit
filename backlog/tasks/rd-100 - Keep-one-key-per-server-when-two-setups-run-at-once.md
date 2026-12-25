---
id: RD-100
title: Keep one key per server when two setups run at once
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T01:09:37Z'
updated_date: '2026-12-25T02:50:20Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (3.4), carried from DRAFT-43. Two setup runs for the same host at once can both find no kept key and each make one, and both files stay valid in the helper. The owner chose (2026-12-24) a lock per server: a second setup for the same server, in any letter case, waits until the first ends, saying so, and Ctrl+C stops it; setups for different servers run side by side, and doctor HOST, which changes nothing, takes no lock.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A redit-local setup for a server, in any letter case, waits while another setup for that server runs, saying so, and goes on once that one ends; Ctrl+C while it waits stops it with nothing changed.
- [x] #2 Setups for different servers do not wait for each other, and redit-local doctor HOST takes no lock.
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
1. folderlock.go: lockAt(file, wait) shared by lockSessions; ensurePrivateDir for the servers folder, shared with writeServerKey.
2. setup.go: after this computer's key, lockServer takes servers/.setup-ID.lock, ID from the lowercased host's SHA-256, not in Check mode; held, it says Waiting and tries again each second until it gets it or ctx ends.
3. output: SetupWaiting, SetupLockFailed; stopped while waiting reuses SetupStoppedAtQuestion.
4. Tests: a second setup waits and goes on once the first lets go, in a synctest bubble; Ctrl+C while waiting; different hosts and letter case; doctor takes none.
5. Docs: DESIGN, safety.md (what servers/ holds), CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-24: the owner chose a lock per server over keeping only the server's key at setup's end, which has a race of its own: a first setup ending last would delete the key the server holds. setup takes an flock on servers/.setup-ID.lock, ID the first 16 hexadecimal digits of the SHA-256 of the host in lower case, after this computer's key and before the server's kept key is looked up, and holds it until Run returns, through the questions, the key's keeping, the install and the SSH config. A held lock is said once with SetupWaiting and tried again each second (setupLockWait) until it is taken or ctx ends, which says SetupStopped (renamed from SetupStoppedAtQuestion, since it is now also said while waiting). doctor HOST takes none. lockAt is now shared by lockSessions; ensureServersFolder makes the servers folder private, shared with writeServerKey; the editor question, this computer's key, the lock and the server's key moved into prepareHere, which keeps Run within funlen. Review (code-reviewer): the blocker, TestSetupLockFails passing only on Windows, is fixed by putting a folder where the lock file goes, which fails the same everywhere; a folder that cannot be made is now SetupFailed, as when a key is kept there. Added TestSetupWaitsBeforeTheKey, which fails if the lock were taken after the kept key is looked up; the tests share holdSetupLock; comments fixed; DESIGN says setup goes on without the lock on a file system without locks and that the lock file stays. The reviewer's suggestion that servers remove take the lock is DRAFT-59 now; letter case outside ASCII is noted in setupLockFile's comment. Docs updated: docs/DESIGN.md, .claude/rules/safety.md (the lock files in servers/), CHANGELOG.md; SECURITY.md and decision 0017 make no promise this changes. Tests: TestSetupWaitsForAnother, TestSetupWaitsBeforeTheKey, TestSetupStopsWhileWaiting, TestSetupCheckTakesNoLock, TestSetupRunWaitsBeforeTheServer, TestSetupLockFails, and the pinned lines. verify passed and every test passed in WSL. Manual check for the owner: run redit-local setup HOST in two terminals at once and hear the second say Waiting until the first ends.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A second redit-local setup for the same server, in any letter case, now waits until the first ends, saying so, and Ctrl+C there stops it with nothing changed, so two setups never both give the server a key. Setups for different servers run side by side, and doctor HOST takes no lock. To try: run redit-local setup HOST in two terminals at once.
<!-- SECTION:FINAL_SUMMARY:END -->
