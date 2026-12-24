---
id: RD-68
title: Ask which computer when redit cannot prove the connection's
status: To Do
assignee: []
created_date: '2026-12-24T06:06:14Z'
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
- [ ] #1 With no proven socket and one helper answering, redit asks before opening, naming the computer, and a proven socket is used without a question, tested.
- [ ] #2 REDIT_CHOOSE_COMPUTER, DESIGN.md, SETTINGS.md and the README describe the new default.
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
