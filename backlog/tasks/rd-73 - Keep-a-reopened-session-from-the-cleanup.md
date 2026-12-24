---
id: RD-73
title: Keep a reopened session from the cleanup
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T15:00:31Z'
updated_date: '2026-12-24T15:15:56Z'
labels: []
dependencies: []
ordinal: 110000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (3.1). redit-local sessions open N starts the editor on a kept session's copies but marks nothing, so RemoveOld at the next start of redit-local run, or the hourly sweep, deletes the folder once its name says it is older than 14 days, possibly while the user is recovering from it in the editor. Reopening should count as a new start of the 14 days, recorded in the folder's about file, and the line redit-local sessions says should say how long the copies are now kept.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local sessions open N records when it reopened the session, and RemoveOld and the sweep keep a folder for 14 days from the later of its making and its last reopening, tested.
- [x] #2 The Opened line of redit-local sessions open says the copies are kept for 14 more days, pinned by a test.
- [x] #3 README, DESIGN.md and SECURITY.md say that reopening keeps the copies for 14 more days.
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
1. Add a Reopened time to the about file (sessionAbout). 2. redit-local sessions open N writes it, through the folder's os.Root, before starting the editor. 3. RemoveOld keeps a folder whose about says it was reopened in the last 14 days; the sweep uses RemoveOld. 4. SessionOpened says the copies are kept for 14 more days. 5. Tests, docs (README, DESIGN.md, SECURITY.md, CHANGELOG).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
redit-local sessions open N now writes the time into the folder's about file (Reopened) before starting the editor, through the folder's os.Root, and opens nothing when that cannot be written (SessionNotMarked). RemoveOld, which the hourly sweep also calls, keeps a folder while either its making or its last reopening is within 14 days (lastUsed). A folder from before RD-70 gets an about file with Guessed set and no paths, so its copies are still found anew at each look; the review showed that freezing oldCopies' guess would make an editor's swap file beside a copy permanent. CountDropped still counts by making time, so HelperNotOpenedDropped keeps saying 14 days after it was made. Tests: TestRemoveOld (reopened 13, 14 and 15 days ago, and a time before the making), TestSessionsOpen (the about file), TestSessionsReopenOld (a swap file during reopen), TestSessionsOpenNotMarked (Unix, an unwritable folder), TestSessionsLines and TestDoctorLines. verify passed on Windows; the sessions tests passed in WSL. Docs updated: README step 4, DESIGN.md (sessions), SECURITY.md (where copies are kept), CHANGELOG (the sessions line), doctor's and the helper's comments. Review: one bug (the frozen guess) and three should-fix items fixed; the sweep-against-reopen race went to DRAFT-52; the unused sessionsCmd in the test was removed. Manual check for the owner: after a cancelled edit, run redit-local sessions open 1 and hear the Opened line end with They are now kept for 14 more days.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local sessions open N records the reopening in the session's about file, and the cleanup keeps the folder 14 days from then, so copies being recovered are not removed from under the editor. The Opened line says they are kept for 14 more days. Try: cancel an edit, run redit-local sessions open 1, and listen to the line.
<!-- SECTION:FINAL_SUMMARY:END -->
