---
id: RD-96
title: >-
  Count a connection lost after the helper answered as a handshake problem, or
  document it
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T03:08:36Z'
updated_date: '2026-12-24T20:24:06Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-66's review. connect.go falls back to a terminal editor when isSilent(err) holds for any error from the handshake, including a connection lost after the helper sent a valid challenge, while DESIGN.md says any problem after a helper answered stops with its problem. Falling back is safe (nothing is written and no session opened), but code and design disagree. Either wrap errors after the helper's challenge so isSilent does not count them, or say in DESIGN.md that a connection lost during the handshake counts as no helper.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 DESIGN.md says that a connection that ends or goes silent during the handshake counts as no helper, as the code does.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Chose to document rather than change the code: falling back after a connection lost mid-handshake opens nothing and writes nothing, and a helper that drops the connection then most likely stopped, as one not running does; stopping with a problem instead would leave the user with no editor. DESIGN.md's sentence on the handshake now says so. Docs only.

DoD 1 and 2 do not apply to a docs-only change, which CI skips; DoD 7: nothing users notice changed.

Review follow-up: the sentence after the new one began 'So does a key on the server that is missing', which then read as if a missing key also fell back; it now says that such a key also stops with its problem.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
DESIGN.md now says, as the code does, that a connection lost during the handshake counts as no helper, so redit falls back to the terminal editor.
<!-- SECTION:FINAL_SUMMARY:END -->
