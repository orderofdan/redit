---
id: RD-7.1
title: The profile block for EDITOR and VISUAL in core
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T23:55:48Z'
updated_date: '2026-12-20T00:42:31Z'
labels:
  - core
dependencies: []
parent_task_id: RD-7
ordinal: 37000
---

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 core chooses the startup file for a login shell and the lines that set VISUAL and EDITOR to redit's path, refuses a shell it does not know and a path that is not plain, and sets a marked block the way the SSH config's block is set, sharing that code.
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
Split SetHostBlock into a shared setBlock(text, name, lines); add core/profile.go with ProfileFor(shell, exists, redit) and SetProfileBlock; tests and a fuzz seed.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
core/profile.go: ProfileFor chooses the file and lines per login shell; SetProfileBlock shares setBlock with SetHostBlock, which was split for it; ErrBrokenBlock's text no longer says host. Tests: TestProfileFor, TestProfileForUnplainPath, TestSetProfileBlock; core coverage stays at 100 percent. FuzzSetHostBlock covers the shared setBlock. The new functions have no caller until RD-7.3, so the three subtasks are pushed together, after one review of RD-7 as a whole.

Definition of Done item 7: the CHANGELOG entry for this work is written once, under RD-7.3, where people using redit first notice it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Part of RD-7: see RD-7's summary. Reviewed twice with RD-7 as a whole; every finding is fixed or recorded in RD-7's notes.
<!-- SECTION:FINAL_SUMMARY:END -->
