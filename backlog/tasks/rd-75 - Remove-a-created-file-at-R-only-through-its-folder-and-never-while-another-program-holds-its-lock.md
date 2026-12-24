---
id: RD-75
title: >-
  Remove a created file at R only through its folder, and never while another
  program holds its lock
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T00:53:31Z'
updated_date: '2026-12-24T16:26:52Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-61's review. uncreate (write.go) and removeIfSame (kept.go) check that a name still leads to the file redit made and then remove it by name. Under sudo, in a folder another user may write, a folder earlier in the path could be swapped for a link between the check and the removal, so root would unlink the same base name in another folder. Open the folder with os.OpenRoot and do the look, the read and the removal through it, so the unlink happens in the folder that was checked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 uncreate and removeIfSame look at, read and remove a created file through an os.Root of the folder they checked, tested with a folder swapped for a link between the steps.
- [x] #2 R removes a file an unfinished write created only while no other program holds a lock on it, and otherwise says it was left, tested.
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
Open the file's folder with os.OpenRoot in uncreate and removeIfSame, look, read and remove through it; removeIfSame locks the file and leaves one another program holds a lock on (RemoveLocked); tests with a folder swapped by a hook and a held lock; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Widened on 2026-12-24 with the owner's go-ahead after the fifth outside review: removeIfSame, which R uses to remove a file an unfinished write created (kept.go), takes no lock, while uncreate leaves a file another program holds a lock on (RD-62). Both are the same removal, so they are done together.

uncreate and removeIfSame now open the file's folder once with os.OpenRoot (openFolder) and look, read and remove through it, so a folder on the path swapped for a link between the look and the removal cannot move the removal elsewhere. removeIfSame opens the file through the root (openRegularIn), read-write where it may since a Linux NFS client takes a flock only on a file opened so, takes its lock and holds it through the removal; another program's lock gives errLocked, which removeMade says with output.RemoveLocked and keeps the record, so the next run asks again. The review showed that os.Root.OpenFile ignores a caller's O_NOFOLLOW and follows a link that stays in the folder (recorded in docs/research/go-toolchain.md), so a failed open counts as the file gone only while the name is still missing, and the identity checks refuse a link opened through; read errors other than too large or not regular are reported as they are (RemoveFailed), not as changed. A folder the user may write but not read cannot be opened as a root, so a created file there is now left in place; this is said in DESIGN.md and decision 0004 and loses nothing. create's removal of a file just made after its Stat fails still goes by name: it runs only on a failed fstat of a file not yet known to anyone. Tests: TestRemoveIfSame (locked by another program, its folder gone), TestRemoveInTheFolderLookedAt (a beforeRemove hook swaps the folder for a link, for removeIfSame and uncreate), TestRemoveIfSameLinkAtTheOpen (a link to a missing name beside it and out of the folder, and the lock held during the removal), TestEditRemoveLocked, and the pinned RemoveLocked line. verify passed on Windows; every test, end-to-end included, passed in WSL. Docs updated: DESIGN.md, .claude/rules/safety.md, SECURITY.md, decision 0004 (Update 2026-12-24, removing a created file), docs/research/go-toolchain.md, CHANGELOG. Review findings were all fixed; whether R on an NFS mount sees another program's lock was not tried on a real NFS mount.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Removing a file redit created, after a failed write or when you press R after a crash, now looks and removes through the file's folder opened once, so a folder swapped for a link cannot move the removal elsewhere. R also leaves a file another program holds a lock on, says so and asks again next time. Nothing to try by hand beyond the usual; the NFS lock case was not tried on a real NFS mount.
<!-- SECTION:FINAL_SUMMARY:END -->
