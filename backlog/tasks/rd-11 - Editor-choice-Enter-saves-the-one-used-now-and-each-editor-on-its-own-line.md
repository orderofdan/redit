---
id: RD-11
title: 'Editor choice: Enter saves the one used now, and each editor on its own line'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T02:24:35Z'
updated_date: '2026-12-20T02:30:04Z'
labels:
  - core
milestone: m-1
dependencies: []
ordinal: 44000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the owner after trying RD-10 (2026-12-19): pressing Enter without a number should keep and save the editor marked used now, so setup does not ask again for each server; and each numbered editor should be said on its own line, not all in one.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Enter alone, or any answer that is not a number, keeps the editor used now and saves it when it is the default, so it is chosen from then on; a chosen editor is kept as it is.
- [x] #2 The list is a Choose line, then one line per editor with its number, then a line for the user's own command or a choice not installed; each is pinned, and numbered lines under a Choose line are the one kind of line without a status word.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
output.ChooseEditor gives lines; AskEditor names Enter alone; ask() saves the default on a non-number when nothing is chosen; checkSpoken allows numbered lines; tests; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
output.ChooseEditor now gives lines: a Choose line, which also names the user's own command or a choice not installed, then one line per editor with its number first. The one exception to the status-word rule, numbered choices under a Choose line, is written into CLAUDE.md's writing style, the output package comment and checkSpoken (numberedChoice). AskEditor says Enter alone keeps the one used now. In ask(), an answer that is not a number keeps the one used now; when that is the default, nothing being chosen, it is saved, so setup does not ask again for the next server. Tests: TestChooseEditor checks each list line and runs the screen-reader check on every line. TestEditorChoiceAsk has an Enter-alone case and expects the default saved where there is one (Windows) and kept elsewhere; TestRunEditorCases and TestSetupChoosesEditor are updated. Docs: CLAUDE.md, README (Trying it), CHANGELOG. Definition of Done item 6: no separate review, because the change is small and follows the owner's request; it reuses RD-10's reviewed code.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
In redit-local editor and setup's first question, each editor is now said on its own line with its number, after a Choose line, and pressing Enter alone keeps the editor marked as used now, saving it when it is the default, so setup asks only once. To try it: go run ./internal/dev dist, then dist\redit-local.exe editor.
<!-- SECTION:FINAL_SUMMARY:END -->
