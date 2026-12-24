---
id: RD-95
title: Check what setup and doctor say after a kept config whose block ssh ignores
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T04:35:01Z'
updated_date: '2026-12-24T20:24:16Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-65.5's review. When another program changed the SSH config after setup wrote its block and ssh -G then found no forward, setup now keeps the config, with its block, and says so. A second setup run may find its block already there and change nothing, while ssh still lacks the forward. Check what setup and redit-local doctor HOST say then, and make one of them name the problem.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When setup's block for the host is already in the config and ssh -G shows no forward, setup says so and doctor HOST counts it as a problem, tested.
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
When setup's block for the host is already in the SSH config, setup now runs ssh -G (checkForward, sharing forwardsSocket with writeConfig) and, when ssh ignores the block, ends with output.ConfigBlockIgnored as a problem and exit 1, rather than Unchanged or Done; the server's agreed changes are still made first. A check, redit-local doctor HOST, leaves it out, as doctor's own look at the forward already says DoctorNoForward for the host. An ssh -G that fails is left to the other checks. TestSetupUnchanged's table covers set up, a check, lines ignored, lines ignored in a check, and ssh -G failing; the output line is pinned, sharing checkConfig's wording with ConfigNotUsed. Docs: DESIGN.md (setup's config), CHANGELOG. Review: the first version said the line as Skipped and still ended Unchanged with exit 0, and doctor HOST would have said it twice; both were fixed. verify passed on Windows; the tests passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local setup ends with a problem when its lines are in your SSH config but ssh ignores them, rather than saying the server is set up.
<!-- SECTION:FINAL_SUMMARY:END -->
