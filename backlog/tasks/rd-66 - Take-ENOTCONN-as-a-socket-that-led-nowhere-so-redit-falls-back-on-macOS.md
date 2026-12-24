---
id: RD-66
title: Take ENOTCONN as a socket that led nowhere, so redit falls back on macOS
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T02:30:29Z'
updated_date: '2026-12-24T03:11:52Z'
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
- [x] #1 A write that fails with ENOTCONN on a socket whose helper is not there is taken as no helper, and redit falls back, tested.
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
Add syscall.ENOTCONN to connectionLost in internal/remote/problem.go, which isSilent (no helper: fall back) and SessionProblem (connection closed) use; test both with ENOTCONN wrapped as the write gives it.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
connectionLost in problem.go counts syscall.ENOTCONN, so isSilent takes it as no helper and redit falls back, and SessionProblem says ConnectionClosed for it rather than 'send a message'. syscall.ENOTCONN exists on every system redit and redit-local build for, Windows included (an invented Errno there). Tests: TestIsSilent, new, a table of closed, reset, broken pipe, not connected, timed out and a wrong key (not silent); TestSessionProblem's not-connected case. Docs: the comment on isSilent; docs/research/macos-freebsd-servers.md Update 2026-12-24 with the CI run; DESIGN.md lists no such errors, and no changelog line since macOS servers are still unreleased. Review: no bugs; its should-fix, that a connection lost after the helper answered also counts as no helper, which DESIGN.md does not say, predates this change and is DRAFT-37. The race could not be reproduced on demand; the macOS CI run of this push is the check.

DoD 7 is left unticked: macOS servers are not released yet, so no changelog line is needed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
On a macOS server, redit now falls back to a terminal editor when no redit-local answers even when the system reports the closed socket as not connected, as it did once in CI, instead of stopping with 'send a message' problem. Tested by table; nothing for the owner to check.
<!-- SECTION:FINAL_SUMMARY:END -->
