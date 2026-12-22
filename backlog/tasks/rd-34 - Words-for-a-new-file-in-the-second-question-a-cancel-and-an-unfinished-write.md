---
id: RD-34
title: Words for a new file in the second question, a cancel and an unfinished write
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T09:34:37Z'
updated_date: '2026-12-22T09:51:12Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-33: for a new file left empty, the first Enter still says Unchanged: new.conf. If you have not saved yet..., before Not created at the second; and Cancelled and NoneWritten say a new file is untouched or Unchanged. Ask the owner for wording that matches Created and Not created.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 For a new file, the question after an empty result says Empty, a cancel says it was not created, and a write stopped by another file says Not created; files that existed keep today's lines, and a session with both says each.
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
output: NothingChangedWithNew, CancelledWithNew, NoneWrittenWithNew taking existing and new names apart, the old lines when there are no new ones; Empty as a status word; session's callers split their targets; mayCreate's cancel names the files it asked about as not created; pins and session tests.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. output gains NothingChangedWithNew, CancelledWithNew and NoneWrittenWithNew, each taking the files that existed and the new ones apart and giving today's line when there are no new ones; the owner's words for a new file: Empty: NAME, ...press Enter again to leave it uncreated, or C to cancel; Cancelled: NAME was not created; Not created: NAME. redit writes all the files or none. A session with both says each in one line. The session's question, its cancel, and an unfinished write split their targets; the cancels before the files are read (the question which computer, a signal while connecting or looking for the fallback, the create question) split the names with splitMissing, the check the create question already made. Review: no blockers or bugs; should-fixes done: those early cancels; the mixed question now matches the owner's new-file line, Enter again to leave them as they are, or C to cancel, which I chose as the consistent form and report to the owner, where my first draft had told C to leave them; the save and all-or-none sentences are shared constants and NotCreated uses was; are's comment is back on are; the plural lines pinned. Nice-to-haves done: tests for C at the edit question with both kinds (through the computer-question test), for C at the conflict question on a new file someone made (said as not created, true of redit), and short parts instead of wrapped fragments. The existing-only question still says press C to leave it as it is, the owner's earlier wording. Docs: DESIGN; CHANGELOG's line on new files still holds. Tests passed in WSL and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A new file is said as Empty at the second question, not created after a cancel or an unfinished write, apart from files that existed.
<!-- SECTION:FINAL_SUMMARY:END -->
