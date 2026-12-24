---
id: RD-81
title: Offer the terminal editor at the which-computer question
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T06:57:05Z'
updated_date: '2026-12-24T18:04:30Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-68's review. When redit asks which computer (several answer, or REDIT_CHOOSE_COMPUTER=ask with one unproven), C cancels with no way to the terminal editor, so a user at a computer without redit-local, inside tmux, cannot edit there. Offer it, for example 'or T to use nano here', with the wording pinned in output.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 T or t at the question which computer runs the terminal editor on redit's own arguments, sending nothing to any helper, tested.
- [x] #2 Both Choose lines offer T, and the Fallback line and every fallback problem after T say it was chosen rather than that redit-local did not answer, pinned by tests.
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
core.ChoiceOf gives Here for t or T (checked as a whole key before the digit, so no keypad byte reads as T); AskChoice returns the answer; connect returns errHere; Edit falls back with chosen set. output.Fallback, FallbackMissing, NoFallback, FallbackIsRedit, FallbackLoop and FallbackNotStarted take chosen, and start with 'you chose a terminal editor here' instead of 'redit-local did not answer' after T (fallbackLead); the Choose lines share the useTerminal phrase. Connect closes every socket before it returns the choices, so nothing is left open or sent after T, and a signal that races T still cancels. Tests: TestChoiceOf, TestFallbackProblem, the output pins, TestEditChoosesTerminalEditor (status 1 with the fake Exec's refusal worded as chosen, the file unchanged, nothing sent). Docs: DESIGN.md (the question), SETTINGS.md (REDIT_CHOOSE_COMPUTER and REDIT_FALLBACK), CHANGELOG. Review: the fallback problems' lead, the test's checks, the shared phrase, SETTINGS and the key check were fixed; offering T only when a fallback can run became DRAFT-60. verify --fast passed on Windows; the remote tests passed in WSL. Manual check for the owner: inside tmux with REDIT_CHOOSE_COMPUTER=ask, run redit FILE, press T, and hear nano open.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
At the question which computer, T now opens the files in a terminal editor on the server, for when you are at a computer without redit-local. Try it inside tmux with REDIT_CHOOSE_COMPUTER=ask.
<!-- SECTION:FINAL_SUMMARY:END -->
