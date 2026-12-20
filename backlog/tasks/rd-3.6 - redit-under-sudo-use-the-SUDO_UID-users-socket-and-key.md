---
id: RD-3.6
title: 'redit under sudo: use the SUDO_UID user''s socket and key'
status: To Do
assignee: []
created_date: '2026-12-20T18:45:44Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 51000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
sudo visudo and sudo systemctl edit run redit as root. redit then finds the invoking user through SUDO_UID, never HOME alone, and uses that user's sockets and key, which belong to that user, while its own copies stay in root's folder. Decide how a key problem under sudo falls back (RD-3 notes, from the RD-9 review).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Run as root with SUDO_UID, redit connects through that user's socket with that user's key, and never creates anything in that user's home.
- [ ] #2 Without SUDO_UID, or when it names no user, redit behaves as root's own run, and a key that is not usable under sudo is handled as the notes decide.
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
