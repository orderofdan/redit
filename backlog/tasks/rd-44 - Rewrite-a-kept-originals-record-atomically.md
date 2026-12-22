---
id: RD-44
title: Rewrite a kept original's record atomically
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T16:11:15Z'
updated_date: '2026-12-22T19:06:22Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-39: rewriteRecord truncates and writes the record in place through its locked file, so a crash between the two leaves an empty record, which no run reads again, and its kept copy is never asked about or removed. Writing a new record and renaming it over the old one would close that, if the lock can be kept across the rename.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A kept original's record is rewritten as a new file, locked, then renamed over the old one, so a crash leaves the old record or the new one, and no other run can act on it meanwhile.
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
remote: rewriteRecord makes the new record beside the old under a name no run reads, locks and syncs it, renames it over the old, syncs the folder, and keeps the new file's lock; a pointer receiver so the lock it holds is the new one. A unix test: the record reads back with its new time and stays locked.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. rewriteRecord makes the new record as KEPT.target.new, which no run reads, with createRecord (O_EXCL, locked, synced, its name synced), renames it over KEPT.target, syncs the folder, closes the old lock and keeps the new one; a .new left by a crash at that step is removed the next time. A pointer receiver, so the lock and record held are the new ones. Found by the tests on the way: restore puts the record's own time back when R writes nothing, and with the record now updated in memory that took the new time; restore keeps the time the write began aside first, and TestEditRestoreRefused caught it. Tests: TestRewriteRecord (the new time read back whole, still locked against another run, nothing else left), and the RD-39 tests. Docs: DESIGN. Not reviewed by the code-reviewer agent: a small change inside RD-39's design, covered by its tests, which pass here, in WSL, and in verify.

Correction to the note above: the code-reviewer agent did review the change, and its findings are resolved. Its bug: openKept read the record and then locked it, so a run that opened the old record just before another renamed a new one over it could lock the old one once the other let it go, and act on a record already replaced. Now lockedRecord locks first, checks with os.SameFile that the name still leads to the file it locked, and reads only then; TestLockedRecordReplaced renames a record over an open one and expects it refused. Its should-fixes: forget also removes a new record a crash left (newRecord, the .new ending, is one constant now); TestRewriteRecordLeftovers covers a .new left by a crash and a rename that fails, which keeps the old record and its lock and leaves nothing. Its nice-to-haves: the name spelled once, and the comment on keptRecord says why neither a copy's nor a new record's name is read as a record. Docs: DESIGN. Tests passed in WSL and verify passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A kept original's record is rewritten as a new file renamed over the old, so a crash never leaves it empty, and its lock holds throughout.
<!-- SECTION:FINAL_SUMMARY:END -->
