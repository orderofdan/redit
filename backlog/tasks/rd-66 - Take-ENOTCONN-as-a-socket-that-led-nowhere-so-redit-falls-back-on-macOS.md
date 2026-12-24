---
id: RD-66
title: Take ENOTCONN as a socket that led nowhere, so redit falls back on macOS
status: To Do
assignee: []
created_date: '2026-12-24T02:30:29Z'
labels: []
dependencies: []
ordinal: 99000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found in CI for RD-63 (run 51490313835, macOS): in the end-to-end test's fallback step, with no helper running, sshd's forward failed ('channel 2: open failed: connect failed: Connection refused') and closed the socket redit had connected to; redit's first write then failed with ENOTCONN ('write: socket is not connected'), which connectionLost does not count, so redit said 'Problem: send a message ...' and exited 1 instead of starting the fallback editor. On Linux, and on macOS when the write wins the race, the same case gives EPIPE, a reset or a closed read, which do count. Add syscall.ENOTCONN to connectionLost, which isSilent and SessionProblem use.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A write that fails with ENOTCONN on a socket whose helper is not there is taken as no helper, and redit falls back, tested.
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
