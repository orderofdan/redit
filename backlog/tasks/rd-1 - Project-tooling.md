---
id: RD-1
title: Project tooling
status: Done
assignee: []
created_date: '2026-12-19T01:54:44Z'
updated_date: '2026-12-19T13:48:31Z'
labels:
  - tooling
milestone: m-0
dependencies: []
ordinal: 1000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Set up the Go module, pinned tools, the dev program with verify and hooks, and CI, as designed in docs/DESIGN.md and decision 0007, so every later task is checked the same way on every route.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
All four subtasks are done: the Go module and pinned tools (RD-1.1), the dev program with verify (RD-1.2), the guard behind Claude Code's and git's hooks (RD-1.3) and CI on Linux, Windows and macOS (RD-1.4). Each subtask's notes record its tests, docs and review. Definition of Done item 5 does not apply: the tooling writes no user's file. Item 7 does not apply: nothing a redit user sees changed, so CHANGELOG.md is unchanged.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Milestone M0's tooling is in place. go run ./internal/dev verify checks modules, formatting, lint for every system, builds for every target, tests with coverage and the race detector, dead code and vulnerabilities. Claude Code's hooks and git's hooks run the guard, and CI runs verify on Linux, Windows and macOS on every push of code to main.
<!-- SECTION:FINAL_SUMMARY:END -->
