---
id: RD-98
title: Offer T at the question which computer only when a terminal editor can run
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T18:04:24Z'
updated_date: '2026-12-24T21:28:37Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-81's review. The Choose line offers T even when the fallback cannot work, because REDIT_FALLING_BACK marks a loop or neither nano nor vi is installed; pressing T then says why it did not start. Offering T only when FindFallback succeeds would need a second wording of the Choose line and a test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The question which computer offers T only when the fallback editor would start, and T does nothing where it is not offered, tested.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
connect asks ed.FindFallback before the question, which only reads PATH and two variables, and offers T, and takes it, only when a terminal editor would start: output.ChooseComputer(names, terminal), core.ChoiceOf(chunk, n, here), AskChoice(..., here). Tests: TestChoiceOf (T not offered does nothing), the pinned Choose lines with and without T for one and several computers, TestEditChoosesWithoutTerminalEditor. Docs: DESIGN.md (the question), SETTINGS.md (REDIT_CHOOSE_COMPUTER and REDIT_FALLBACK), CHANGELOG. Review: no bugs; the one-computer line, SETTINGS.md and a variable's name were fixed. A misspelled REDIT_FALLBACK now removes T from the question silently, which SETTINGS.md says. verify passed on Windows; every test passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The question which computer offers T only when a terminal editor would start on the server.
<!-- SECTION:FINAL_SUMMARY:END -->
