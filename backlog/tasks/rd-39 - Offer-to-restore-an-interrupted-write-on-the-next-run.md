---
id: RD-39
title: Offer to restore an interrupted write on the next run
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T15:33:18Z'
updated_date: '2026-12-22T16:14:53Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When a write is cut off by a crash, a kill or a power cut, the file may be left short while redit's private copy of its original stays in the copies folder, and nothing mentions it again. The owner chose on 2026-12-22: the next redit run on that server says which file was cut off and asks; R puts the original back, written safely as an edit is, D deletes the kept copy, and Enter leaves it and asks again next time.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A kept original carries a record of the file it belongs to, which is removed with it when a write finishes, is undone, or is put back.
- [x] #2 A redit run that finds a kept original with its record says which file's write was cut off and where the original is, and asks: R writes the original back safely and removes the copy, D removes the copy, Enter leaves it for the next run.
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
core.KeptRecord: the file, the real file behind a caller's copy, the server, device and inode, checksums of the original and new content, a batch ID and the time the write began. remote: writeRecords after the conflict check, locked while WriteAll runs; keptWrites and lookAll at the start of a run; offerKept asks R, D or Enter by the file's state; restore through WriteAll into the same file only. output: the questions and their answers. Tests in core, output and remote. Docs: DESIGN, safety rule, decision 0004, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the RD-2.3.2 review: a copy that could not be deleted after a finished write looks like one from a failed write; offering to restore it would undo a finished edit. Mark copies from failed writes (for example by renaming them) before offering any restore.

Built 2026-12-22, after four reviews. Each original WriteAll keeps gets a record beside it, NAME.123.target, written once no file is a conflict and before any is written: the file written, the real file behind a caller's copy (callerReal, only where nameFiles changed the name), the server's name, device and inode, the checksums of the original and of the new content, a random ID shared by the session's files, and the time the write began. It is locked (flock) while WriteAll runs and removed with its copy, so a record that is there and unlocked is a write that did not finish; a write that failed and could not be put back leaves one too. A run reads only its own server's records, in a copies folder only its user may use, and looks at each file without following a link or waiting on a pipe. Only a file that holds its original is settled without a word, and only while no other file of its session holds the edit; a file holding the edit is always asked about, partway (another file of the session does not hold it) or finished; a cut file is asked R, D or Enter; a file gone, replaced, changed more than a minute after the write began, a caller's copy (named by its real file in every case), or one whose kept copy no longer has the original's checksum offers only D and Enter. R writes through WriteAll into the same regular file only (Expect, O_NOFOLLOW), after checking the kept copy's checksum and giving the record the time of this write; when nothing is written, the record keeps its own time. Reviews: the first found a blocker, a missing file created on R, and four bugs (caller copies, a write in progress seen by another run, a record outliving a finished write, links and pipes at the name); the second five bugs (relative names taken for caller copies, a stale record offering to undo a later edit, a batch settled partway without a word, a record failure said generically, restore failure wording); the third two (a batch's original deleted after Enter, caller-copy wording lost when gone); the fourth two (the record's time moved by a refused R, so a change made while asking was not seen; a damaged caller copy's wording). All fixed, each with a test that fails without its fix where it can be shown: TestEditRestoreRefused, TestPartialAskedAgain, TestLookAll, TestKeptState, TestKeptWrites, TestWriteRecords, TestWriteRecordsFails, TestRestoreOnlyTheSameFile, TestRestoreNotThroughALink, TestRestoreProblem, TestEditOffersKept, TestEditOffersKeptByState, TestEditOffersKeptInTurn, TestEditRestoresPartial, and core's TestKeptRecord and TestRestoreAnswerOf. Left, recorded: a change that keeps an old modification time (cp -p, touch -d) is not seen as a change, but R still needs a key press; the record's new time is written in place, so a crash then leaves a record no run reads (DRAFT-38); a session's new files have no record; copies without a record, from a crash between removing the record and the copy or a restore that failed, are not cleaned up (DRAFT-27 is about bounding kept folders on the computer). Docs: DESIGN, .claude/rules/safety.md, decision 0004 Update, CHANGELOG. Manual check for the owner, on a scratch file: start redit on it, apply, and kill -9 redit at the write (hard to time by hand; the tests cover it); then run redit again and press R. Tests passed here, in WSL with the end-to-end tests, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When a write did not finish, the next redit run on that server says so first and asks: R puts the original back where that is safe, D deletes the kept copy, Enter leaves it; files that hold their original are settled without a word.
<!-- SECTION:FINAL_SUMMARY:END -->
