---
id: RD-61
title: Keep a record for a file a session creates
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T00:22:47Z'
updated_date: '2026-12-24T01:05:05Z'
labels: []
dependencies: []
ordinal: 86000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 3.1), checked against the code. A file a session creates has no kept original and so no record (record.go skips files with no kept copy). A session cut off after creating one is seen only by its other files, which can be wrong: with redit new.conf a.conf killed after new.conf is written, the next run sees a.conf holding its original and removes its record without a word, leaving the session half applied; with redit a.conf new.conf cut while new.conf is written, the run says a.conf's write finished while new.conf is empty or partial, which a folder such as sudoers.d or conf.d loads. Write a record for a created file that says it did not exist, count it when deciding whether a session holds its edit, and let R remove the file again only while its name still leads to the file redit made.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A cut-off session that created a file is never settled without a word while the created file holds content, and the question names the created file, tested.
- [x] #2 R for a created file removes it only while its name leads to the file redit made, and never writes through a link, tested.
- [x] #3 DESIGN.md, decision 0004 and the safety rules describe the new record.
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
core.KeptRecord gets New (key new=true). prepareChange keeps an empty copy for a file it creates, and writeRecords writes its record with the made file's device and inode. lookAtFile for a New record: gone is settled, the new content is finished, anything else is cut; a changed one is settled, since nothing would be offered but forgetting it; the damaged check does not apply. Batch logic unchanged, so a finished new file holds its siblings and a cut one makes them partial. R removes the file only while the name leads to the file redit made, not a link, holding what the question saw; D forgets the record and leaves the file; Enter leaves both. New wording in output for the question, removed, forgotten and left lines, and the problems. putBack, settle and abandon drop the record after removing a created file. Tests in core, remote (state and edit through the pseudo-terminal), output; docs: DESIGN.md, decision 0004 Update, safety rules.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
core.KeptRecord has New (key new, missing read as false, a bad value refused). prepareChange keeps an empty copy for a file it creates (removing the file again when the copy cannot be kept), create records the made file's information, and writeRecords writes New=p.created. putBack, settle and abandon drop a created file's copy and record only after removing it; when removing fails, the record stays for the next run. In kept.go, madeState maps a New record's states: gone is settled; empty as made is cut; the new content is finished or partial by the session; anything else is cut; changed, replaced or unreadable is asked about with D and Enter only (InterruptedMadeChanged), as for a file that existed. A created file holding the edit therefore keeps its session's other files from being settled without a word. R calls removeMade, whose removeIfSame removes only while the name, not a link, leads to the file the question looked at and holds the same bytes; lookAtFile and removeIfSame share readUnfollowed. New wording, pinned in output: InterruptedMade, InterruptedMadePartial, InterruptedMadeFinished, InterruptedMadeChanged, Removed, MadeForgotten (status Done), MadeLeft, RemoveFailed (with the rm step) and RemoveChanged. Tests: core TestKeptRecord (new, missing, bad); remote TestLookAllMade, TestLookAllMadeReplaced, TestKeptQuestionMade, TestRemoveIfSame, TestEditRemovesMade (R, D, Enter, R on an empty one) and TestEditRemoveRefused through the pseudo-terminal, TestWriteAllNew (nothing left in copies), TestWriteAllNewCopyFails, TestPutBackMadeRecord; the empty-file case fails without its fix (checked in WSL). Review: three blockers (missing tests for the empty case, the copy failure and the record kept or dropped) and two bugs (R could never remove an empty created file, as the settled look gave no content or information; RemoveChanged said redit asks again while the next run forgot it) fixed; should-fixes applied: changed created files are asked about rather than settled, abandon keeps the record when removing fails, readRegular's not-regular and too-large count as replaced, the shared read helper, the question tests, askKept split into answerMade, the changelog line amended; nice-to-haves applied: the path said once, a neutral finished line, the rm step. Deferred to DRAFT-35: removing through the folder's os.Root, which also applies to uncreate from RD-29. Decision 0004's Update notes that a redit from before this change would read a New record as an empty original; nothing earlier was released. Docs: DESIGN.md, decision 0004 Update 2026-12-23, .claude/rules/safety.md, CHANGELOG.md (the Unreleased RD-39 line now names removing a created file).

Second review: no blockers or bugs; applied its should-fixes: a created file whose name leads to another file by then (ErrNotMade) drops its record, since the user is told at once and the empty copy protects nothing, through one pending.unmake used by putBack, abandon and settle; readUnfollowed looks at the name first and refuses anything but a regular file before opening it, as prepare does, and lookAtFile uses it; TestUnmakeRecord covers putBack, abandon and settle each with a file removed, another file at the name and a removal that fails (a folder made read-only; skipped as root); the partial question's opening (heldEdit) and the D and Enter ending (keepMade) are shared in output; TestLookAllMade's comment is right again. Also applied: newTestFile is shared by the unix tests that named a new file inline; openKept keeps a created file's record when its empty copy is missing; look notes that a created file is never a caller's copy. DRAFT-35 has an acceptance criterion. The plan's 'a changed one is settled' was replaced during the first review by asking with D and Enter, as these notes say.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A file a redit session creates now has a record like an existing file's original, so after a crash or kill the next run knows it: a session cut off after creating a file is no longer settled half applied without a word, and its question says redit created the file. R removes it, only while it is still the file redit made and holds what the question saw, D keeps it and stops asking, and Enter leaves it; a created file changed since is offered only D and Enter. Tested through the pseudo-terminal in WSL; the owner can try it with redit new.conf old.conf on a scratch folder, killing redit during the write as in the RD-39 check.
<!-- SECTION:FINAL_SUMMARY:END -->
