---
id: RD-8
title: Replace the real sleeps in internal/remote's session tests
status: To Do
assignee: []
created_date: '2026-12-19T22:33:09Z'
labels:
  - tooling
dependencies: []
ordinal: 35000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/remote/session_linux_test.go sleeps for real in the handshake tests: time.Sleep(handshakeTimeout + time.Second), time.Sleep(2 * handshakeTimeout), and two 100 ms sleeps that let a hello arrive or redit reach the handshake. .claude/rules/tests.md allows real waits only while polling another process. Move these to testing/synctest, or to waits on a signal, so the tests are faster and follow the rule. Found in the second review of RD-2.6.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 No test in internal/remote sleeps for real except to poll another process, and the handshake timeout tests still check the same behaviour.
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
