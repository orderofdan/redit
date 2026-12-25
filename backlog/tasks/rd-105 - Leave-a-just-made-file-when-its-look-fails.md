---
id: RD-105
title: Leave a just-made file when its look fails
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T04:56:53Z'
updated_date: '2026-12-25T09:13:42Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-104's review. In create, when f.Stat fails right after O_CREAT|O_EXCL, the new file is removed by its full path with no identity check and not through its folder (write.go, 'just made, empty; without its identity, not removable through its folder'), unlike every other removal of a created file, which SECURITY.md and safety.md describe. Leave it empty instead, as create does when another program holds a lock on it, and test it with a seam for the failing Stat.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When looking at a file create just made fails, the file is left, empty, and never removed by its name, and a test shows it.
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
1. Add a test-only seam for the look at the made file in create. 2. On a failed look, close the file and leave it, as for a file another program locked. 3. Test it. 4. Update SECURITY.md, safety.md and DESIGN where they describe the removal of a created file.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
create no longer removes a file it just made by its full path when looking at it fails; it leaves it empty and returns a LeftEmptyError, which WriteProblem says with output.CreateLeftEmpty, so the user knows an empty file is there. TestCreateLookFails drives it through WriteAll with the lookAtMade seam failing and pins the line; TestWriteProblem and the output test pin the wording. The reviewer found the create comment wrongly promised a next try that asks, that the user was not told about the file left, that decision 0004, DESIGN's other paragraph and WriteAll's doc comment still said every failure removes the file; all fixed. The nice-to-have about TestCreateLockedAtOnce restoring afterCreate twice was left, as that test resets it before its checks on purpose. Docs updated: SECURITY.md, docs/DESIGN.md (two places), .claude/rules/safety.md, decision 0004 (Update 2026-12-25), CHANGELOG.md. verify and the full WSL suite pass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When redit cannot look at a new file the moment it creates it, it leaves the file there, empty, and says so with a Problem line, instead of removing whatever is at the name by then without a check. The case cannot be caused by hand; the test makes the look fail through a seam.
<!-- SECTION:FINAL_SUMMARY:END -->
