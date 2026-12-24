---
id: DRAFT-37
title: >-
  Count a connection lost after the helper answered as a handshake problem, or
  document it
status: Draft
assignee: []
created_date: '2026-12-24T03:08:36Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-66's review. connect.go falls back to a terminal editor when isSilent(err) holds for any error from the handshake, including a connection lost after the helper sent a valid challenge, while DESIGN.md says any problem after a helper answered stops with its problem. Falling back is safe (nothing is written and no session opened), but code and design disagree. Either wrap errors after the helper's challenge so isSilent does not count them, or say in DESIGN.md that a connection lost during the handshake counts as no helper.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->
