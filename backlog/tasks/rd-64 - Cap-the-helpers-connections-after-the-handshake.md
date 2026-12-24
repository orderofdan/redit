---
id: RD-64
title: Cap the helper's connections after the handshake
status: To Do
assignee: []
created_date: '2026-12-24T00:22:49Z'
labels: []
dependencies: []
ordinal: 89000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 3.6), checked against the code. The helper's limits on sessions (20 at once, 20 a minute) are checked only after the open message is read, and Serve has no cap on connections. After the handshake a frame may be 64 MiB and readFrame allocates it from its length before reading, while the idle deadline resets on every byte, so a peer holding the key, such as root on a server set up for this computer, can hold many connections each with almost 64 MiB of memory. Cap the connections past the handshake and refuse more with a line the server prints, and keep the 4 KiB limit before the handshake.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Connections past the handshake beyond the cap are refused without reading their frames, and redit prints a problem that says the helper is busy, tested.
- [ ] #2 A frame's memory is not allocated beyond what has arrived, or the total memory held by frames in progress is bounded, tested.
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
