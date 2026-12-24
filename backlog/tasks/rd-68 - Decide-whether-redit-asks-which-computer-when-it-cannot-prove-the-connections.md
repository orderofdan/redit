---
id: RD-68
title: Decide whether redit asks which computer when it cannot prove the connection's
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T06:06:14Z'
updated_date: '2026-12-24T06:57:07Z'
labels: []
dependencies: []
ordinal: 101000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's choice, 2026-12-24, from the outside review of 2026-12-23. Today, when no socket is proven to be this SSH connection's (inside tmux or screen, or when the ancestor check fails) and one helper passes, redit opens the files there without asking (owner, 2026-12-20). The new default: when the connection is not proven, redit asks which computer even when only one helper answers, naming it, so files never open on another person's screen by surprise; a proven socket is still used without a question. REDIT_CHOOSE_COMPUTER=ask still asks every time; decide whether a value keeps the old behaviour, and record the change in DESIGN.md, SETTINGS.md and a dated Update to the decision or design entry of 2026-12-20.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 REDIT_CHOOSE_COMPUTER, DESIGN.md, SETTINGS.md and the README describe the new default.
- [ ] #2 The owner's decision is recorded in decision 0003, and a test pins that a proven socket never asks and an unproven one asks only with REDIT_CHOOSE_COMPUTER=ask.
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
Make asking the default, then, after the review showed a second plain ssh window asks too, follow the owner's second choice: keep the default of 2026-12-20.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The existing ask value already asked only when the connection was not proven, so the change is the default: main.go's choosesAsk gives AskForOne true unless REDIT_CHOOSE_COMPUTER is auto, in any case; an unknown value is said and asks, which opens nothing on a computer the user did not pick. Under sudo the variable does not arrive, so redit asks there too when it cannot tell. The README does not name the variable. Tests: TestChoosesAsk; TestEditUnprovenComputer now covers unproven and asked, unproven with auto, and proven, which never asks; TestAsks keeps REDIT_CREATE; output pins the new unknown-value line. Docs: DESIGN.md, SETTINGS.md, CHANGELOG.md's line, which describes unreleased behaviour, now says redit asks.

Review: one blocker (the README), one bug (decision 0003's Update) and four should-fixes, but its central finding changed the decision: with asking as the default, a second plain ssh HOST window to the same server asks before every edit too, as only one window's forward can be the proven one. Asked again with that, the owner chose to go back to the default of 2026-12-20 (2026-12-24). The code, its docs and the changelog were restored; decision 0003 has an Update recording both choices and why; TestEditUnprovenComputer keeps its third case, a proven socket that never asks even with ask set. The reviewer's out-of-scope point, no way to the terminal editor at the which-computer question, is DRAFT-42. Title and criteria reworded to the outcome.

DoD 7 is left unticked: nothing users notice changed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The owner kept redit's default: when it cannot prove which computer you connected from and one helper answers, redit opens the files there and names the computer; REDIT_CHOOSE_COMPUTER=ask makes it ask. Decision 0003 records why, and a test now pins that a proven connection never asks. Nothing changes for the owner.
<!-- SECTION:FINAL_SUMMARY:END -->
