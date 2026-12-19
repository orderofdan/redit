---
id: DRAFT-13
title: >-
  Refuse a local key others can read, and share key reading between redit and
  redit-local
status: Draft
assignee: []
created_date: '2026-12-19T18:15:52Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-2.4.4 review: redit refuses a key on the server that other users can reach, but redit-local's ReadKey does not check the key on this computer, on any system. KeyError and the read-then-ParseKey steps are also near copies in internal/remote and internal/local. When setup creates the key (RD-2.5), the helper should refuse one that others can read (a mode check on macOS and Linux, the access list on Windows) and the two sides should share what they can.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit-local run refuses a key that other users can read, with a line naming the fix, on every system.
<!-- AC:END -->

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
