---
id: RD-69
title: 'Write SECURITY.md: what redit guarantees and what it trusts'
status: To Do
assignee: []
created_date: '2026-12-24T06:07:54Z'
labels: []
dependencies: []
ordinal: 102000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's choice, 2026-12-24, from the outside review of 2026-12-23. A document for users, linked from the README: what redit guarantees for the files it writes (in-place writes, all or none, the conflict check and lock, kept originals and the R question, created files), what it cannot (programs that take no lock, the one-minute window, crashes between steps), the trust between a server and this computer (the key, what a server holding it can and cannot do, the limits on memory and sessions), how long copies are kept on each side and where, how to recover after a failure, and how to report a security problem. Plain sentences, no tables.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 SECURITY.md covers the guarantees, the limits, the trust between servers and this computer, how long copies are kept, recovery and reporting, and the README links it.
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
