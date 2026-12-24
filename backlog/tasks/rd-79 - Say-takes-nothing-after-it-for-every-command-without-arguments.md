---
id: RD-79
title: Say takes nothing after it for every command without arguments
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T09:32:11Z'
updated_date: '2026-12-24T17:38:33Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-71 review: redit-local stop x, editor x, version x and run x fall through to LocalUsage, which says it does not know the command stop, although it does. output.TakesNothing(command) now serves log and history; the other commands without arguments should use it too, pinned in TestMainUsage.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local run, stop, editor, log, history, version and --version given arguments say that the command takes nothing after it, pinned in TestMainUsage.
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
Change the output lines, pin them, update docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
One takesNothing list in main.go serves every command without arguments, replacing the closures for log and history. Docs: CHANGELOG only; no other doc named the old fall-through. Review: the seven closures became one list.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local run, stop, editor and version given extra words say they take nothing after them. Try redit-local stop x.
<!-- SECTION:FINAL_SUMMARY:END -->
