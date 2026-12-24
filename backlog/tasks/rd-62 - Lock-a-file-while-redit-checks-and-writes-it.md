---
id: RD-62
title: Lock a file while redit checks and writes it
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T00:22:47Z'
updated_date: '2026-12-24T01:47:36Z'
labels: []
dependencies: []
ordinal: 87000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 4.2), checked against the code. Nothing locks the file redit writes: two redit sessions that both compare the content before either truncates both write, and the first one's edit is lost without a question. The window is from the comparison to the truncation, milliseconds on a local disk, longer on a slow one. In the same way, putting the original back after a failed write (putBack, and the undo in replace) writes over whatever the file holds without checking it still holds redit's new content. Take a non-blocking flock on each opened file from the comparison until the write ends, which creates no file and changes no inode, mode or time, so sudoedit and visudo are unaffected; say a file another redit is writing is busy; go on without a lock where the file system has none; and check the content before putting an original back.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Putting an original back after a failed write leaves a file that no longer holds redit's new content alone and says so, tested.
- [x] #2 A file system without locks still lets redit write, tested where it can be.
- [x] #3 A second redit applying to a file another redit holds locked waits for it and then asks about the first one's change; one held past five seconds writes nothing and says the file is locked, tested.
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
lockTarget takes flock's exclusive lock in one try on each file as prepare opens it and as create makes it; a lock another holds is errLocked. prepareAll retries prepareOnce, which opens existing files before creating New ones and lets go of all on errLocked, after a pause with some randomness, for up to five seconds, then ErrBusy, or ErrStopped at a signal. A file create made that another program locked at once stays, as appeared. The lock lasts until closeAll. putBack checks through the open file that each written file, created ones included, still holds what WriteAll wrote, and leaves one that changed with ErrChangedMeanwhile. Lines: Busy, ChangedMeanwhile, RestoreBusy. Checked in WSL that visudo -f and crontab -e lock no copy they give the editor.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented as planned. Tests: TestWriteAllWaitsForALock (released after a second: the conflict with the other redit's content; held: ErrBusy, file unchanged, the Busy line) in a synctest bubble, so the five seconds pass at once; TestLockTargetWithoutLocks (a closed file's lock error goes on); TestPutBack (a file changed meanwhile is left, named with ErrChangedMeanwhile and its copy, and the session says ChangedMeanwhile). WSL ran remote and local, end-to-end tests included, which run crontab -e through redit with the lock in place. Research: editor-callers.md Update 2026-12-23 (visudo -f and crontab -e checked; sudo visudo on /etc/sudoers, vipw and systemctl edit unverified, and the worst case written down: five seconds, then the locked line, nothing written). AC 1 reworded: the second redit waits and then asks, which is better than refusing at once; past five seconds it says the file is locked. The undo inside replace, right after a failed write of the same file, is not checked, since the failing write is redit's own and the lock is held. Docs: DESIGN.md, .claude/rules/safety.md, decision 0004 Update 2026-12-23, docs/research/editor-callers.md, CHANGELOG.md.

Review: one bug and seven should-fixes, all applied. The bug: create removed a just-made file whose lock another process held, which would cut its name from under that process; a held lock on a file redit just created now counts as a file that appeared, never removed. The design changed with it: lockTarget no longer waits; prepareAll (now over prepareOnce) lets go of every file when one is locked and tries again after a pause with some randomness, for up to five seconds in all, and a value on stop ends the wait with ErrStopped, so two sessions each holding a file the other needs do not wait on each other, and a signal is acted on at once. putBack's check (pending.unchangedSince) now reports a read error as such rather than as a change, and covers created files too, which are not removed when another program changed them (ChangedMeanwhile without a kept copy, with rm after a look). ChangedMeanwhile says to look at the file first and gives cp or rm as what to do anyway. R against a locked file has its own line, RestoreBusy, without the file named three times. The comment and docs no longer claim sudoedit locks no copy: editor-callers.md lists sudoedit, sudo visudo, vipw and systemctl edit as unverified, in a list of its own, with the worst case. DESIGN.md and the changelog say the lock covers the file redit writes, so two sudoedits of one real file each install their own copy. ErrBusy's text is short and output.Busy has the sentence. Tests added: TestWriteAllLockOrder (two sessions in opposite order both end in a write or a question, never busy; a signal stops the wait), TestWriteAllNewLocked, TestPutBackMadeChanged, TestRestoreProblem's locked case. Left: removeIfSame takes no lock before removing a created file (DRAFT-35 covers that function); the next run's wording for a file another program changed after a failed put-back is RD-65.2's; holdLock is not shared with the record tests, whose steps lock records rather than targets. The criterion about the second redit waiting is #3 (reworded); verify passes and WSL ran remote and local with the end-to-end tests.

Second review: one blocker, one bug, three should-fixes, applied. The bug: a retry made and removed a New file listed before a locked existing file 50 to 100 times in five seconds, in folders that load every file, and widened the window for an empty file without a record; prepareOnce now opens existing files first and New ones last (newLast), keeping results in the changes' order, so waiting creates no file. The blocker: the create branch for a file locked the moment redit made it had no test; create calls a test hook, afterCreate, between making and locking the file, and TestCreateLockedAtOnce locks the file there and checks it is not removed and the write ends in ErrBusy. Both new tests fail without their fixes (checked in WSL): TestCreateLockedAtOnce, and TestWaitCreatesNothing, which counts creations through the hook; both are sequential since the hook is package state. TestWriteAllLockOrder is replaced by TestWriteAllLetsGoWhileWaiting, deterministic: with y locked, the session lets go of x while it waits, and writes once y is free; TestWriteAllWaitLeavesNothing checks a session given up at the time limit or a signal leaves no copy, record or New file. Docs: DESIGN.md, safety.md and decision 0004 say a just-made file another program locked is left empty and found as appeared, and that waiting creates no file. Drafted: a Waiting line while redit waits (DRAFT-36). Left: after a read error, NotPutBack's wording says the file may be incomplete or holds the edit, which a read error does not tell; it stays as the general line for a file not put back.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit now holds a lock on each file it writes, from the check until the write ends, so two redits writing one file at once no longer both write: the second waits for the first, then asks about its change, and after five seconds, or at a signal, writes nothing and says the file is locked. When a later file of a session fails, redit puts earlier files back only while they still hold what it wrote, and leaves one another program changed, with the command to use after a look. Tested in WSL, with the end-to-end tests; the owner can try it by applying two redit sessions of one scratch file at the same moment.
<!-- SECTION:FINAL_SUMMARY:END -->
