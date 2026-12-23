---
id: RD-50
title: Pass redit's line to VS Code as --goto FILE:LINE
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T01:18:24Z'
updated_date: '2026-12-23T02:10:05Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-49's review: VS Code starts at a line with --goto FILE:LINE, which rewrites the file argument rather than adding an option, so lineArg does not fit; a session of one file could use it, with a test for names with a colon.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 With a line from redit and one file, the vscode rule starts VS Code with --goto and the file followed by a colon and the line, so it opens at that line; with no line, or several files, it passes the files as before.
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
rules: gotoArg, the option that takes FILE:LINE, and fileLine, set by AtLine; Start puts the line after the one file. The Windows vscode rule gets --goto. Tests: AtLine, Start with the fake editor, editorFor. Docs: SETTINGS, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. EditorRule gains gotoArg, an option followed by FILE:LINE, and fileLine, which AtLine records for such a rule; groups puts the option and the line after the one file, so the rule lives in one place, and a session of several files gets no line, as editorFor gives a line only to one. The vscode rule on Windows has --goto. Review: its bug fixed, SETTINGS said git passes a line, which it never does; should-fixes done: the research Update on how VS Code reads FILE:LINE, unverified; tests for two files and for a server file named a:5, whose copy SafeName names a_5; the rules comment; the colon's safety noted at gotoArg, with the care a macOS or Linux rule needs; nice-to-haves done: the option and the line in one place, the test's layout, the changelog wording. Docs: SETTINGS, DESIGN, research, CHANGELOG. Manual check for the owner with VS Code installed: redit +12 FILE opens at line 12, closing the tab applies, and two files open with no line.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
With a line from the program that runs redit and one file, VS Code opens at that line through --goto FILE:LINE.
<!-- SECTION:FINAL_SUMMARY:END -->
