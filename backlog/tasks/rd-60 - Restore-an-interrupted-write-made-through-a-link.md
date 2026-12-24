---
id: RD-60
title: Restore an interrupted write made through a link
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T00:22:46Z'
updated_date: '2026-12-24T00:35:34Z'
labels: []
dependencies: []
ordinal: 85000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 3.4), checked against the code. An ordinary edit follows a link (prepare in write.go), but the kept original's record stores filepath.Abs of the name typed, the link itself, with the dev and inode of the file it leads to (record.go). The next run's lookAtFile does an Lstat of that name, sees a link, and says the file was changed or replaced since, offering only D and Enter, so an interrupted edit of, for example, /etc/nginx/sites-enabled/default can only be put back by hand. Record the file the link leads to, keep the typed name for display without making it look like a caller's copy, and keep refusing a name that became a link later.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A write made through a link and cut off is offered R on the next run and R puts the original back into the file the link leads to, tested.
- [x] #2 A record whose file was replaced by a link after the write offers only D and Enter, and a link pointed elsewhere after the write leaves R for the file the write opened, never the link's new target, tested.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
In writeRecords, name in the record the file a link leads to when the name given is a link (EvalSymlinks of the absolute name, falling back to the absolute name), so lookAtFile's Lstat sees a regular file and R writes into it; the dev and inode still come from the opened file, so a link pointed elsewhere between opening and the record makes the record's identity check fail rather than name another file. Tests: a cut write through a link is keptCut and R restores the target; a target replaced by a link later is still keptChanged. Docs: DESIGN.md, safety rules, decision 0004 Update, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
recordedName in record.go names, for a name that is itself a link, the file it leads to (filepath.EvalSymlinks), and otherwise the absolute name as before; only a last part that is a link is resolved, since Lstat and O_NOFOLLOW act on the last part only, so names through linked folders already worked. The record's device and inode stay those of the opened file, so a link pointed elsewhere between opening and the record names a file the record does not match, and only D and Enter are offered (TestKeptLinkMovedBeforeTheRecord checks the record names the new target and the state is changed). The question names the file the link led to rather than the name typed: Shown means the real file behind a caller's copy, and a new record field for the typed name was not worth it, since the real file is the one written and restored. A link pointed elsewhere after the write leaves R for the file written, and R never touches the link's new target (AC 2 reworded after review to say so; TestKeptThroughALink and TestEditRestoresThroughALink pin both). Known and documented in decision 0004: EvalSymlinks also resolves the folders, so on macOS a link in /tmp is asked about under /private/tmp, and the kept copy keeps the link's base name; the existing linkTarget in problem.go resolves folders too, so a third resolver was not added. The new tests fail without the fix (checked in WSL with the old filepath.Abs). Docs: DESIGN.md, .claude/rules/safety.md, decision 0004 Update 2026-12-23. No changelog line: the recovery of RD-39 is still under Unreleased and its line covers this. Review: one blocker (AC 2 as written promised the wrong behaviour for a link re-pointed after the write; reworded and tested), should-fixes applied (the moved-link test now asserts the record's name, notes, docs sentence), the Readlink check added; the last-part-only resolver suggestion was declined as above.

Second review: no blockers; applied its small points: recordedName keeps the resolved file only while it is the file the write opened (os.SameFile with p.info), so a link moved or removed before the record keeps its own name and the question stays true (TestKeptLinkMovedBeforeTheRecord now expects the link's name), the fallback is commented, and the edit test uses a named table. Decision 0004's Update says so. Left: linkedTestFile is not built on session_unix_test.go's resolvedTemp, a small overlap with a different shape (a file, not a folder).

DoD 7 is left unticked: the change is visible, but CHANGELOG.md's Unreleased line for RD-39 already covers putting an original back, which has not been released yet.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A write made through a symbolic link and cut off by a crash or kill can now be put back with R on the next run: the record names the file the link led to, so the question names that file and R writes the original into it, leaving the link alone, even if it leads elsewhere by then. A file replaced by a link after the write, or a link moved before the record was written, is still offered only D and Enter. Tested in WSL with the edit test through a pseudo-terminal; the owner can try it on a scratch file through a link with the kill check used for RD-39.
<!-- SECTION:FINAL_SUMMARY:END -->
