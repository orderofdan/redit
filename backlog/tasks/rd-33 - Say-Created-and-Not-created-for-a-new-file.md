---
id: RD-33
title: Say Created and Not created for a new file
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T08:25:13Z'
updated_date: '2026-12-22T09:36:24Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-29: a new file that redit creates is announced as Saved new.conf, and one left empty as Unchanged: new.conf. Nothing was written. Created and Not created may be clearer to hear; the owner decides the wording.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A new file that redit creates on apply is said as Created NAME, and one left empty as Not created: NAME was left empty, also among other files.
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
output Created (sharing Saved's repairs) and NotCreated; session.write and apply's unchanged end split new from existing files; pins and session tests.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. output.Created shares Saved's repairs (written), and output.NotCreated says a new file left empty, one or several; Created and Not created are new status words. After a write, sayWritten says Created for a new file redit made and Saved for the others, a new one too when the user agreed to write over a file that appeared meanwhile; files left alone are said as Unchanged (existing) apart from Not created (new), and so is the end with nothing changed. Review: its bug fixed, after O over a new file that appeared, redit said Created for a file it wrote over; TestEditCreateConflict's O case now pins Saved and fails without the fix. Should-fix done: TestEditCreateAmongOthers covers saved and left empty, both unchanged, and both written, in order. The second question's and Cancelled's wording for new files is the owner's to choose, DRAFT-34. Nice-to-haves done: splitNew is a plain function with fresh, not created. Left: a new file that appeared holding exactly the user's content is not written and is said as Created. Docs: DESIGN, CHANGELOG. Tests passed in WSL and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A new file redit makes is said as Created, and one left empty as Not created, apart from the other files' lines.
<!-- SECTION:FINAL_SUMMARY:END -->
