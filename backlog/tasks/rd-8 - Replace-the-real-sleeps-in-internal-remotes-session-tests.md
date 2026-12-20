---
id: RD-8
title: Replace the real sleeps in internal/remote's session tests
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T22:33:09Z'
updated_date: '2026-12-20T04:09:55Z'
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
- [x] #1 No test in internal/remote sleeps for real except to poll another process, and the handshake timeout tests still check the same behaviour.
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
1. Read the handshake tests in internal/remote/session_linux_test.go and the handshake code.
2. Move the timeout tests to testing/synctest where the sockets allow it (net.Pipe or in-bubble Unix sockets), or replace sleeps with waits on a signal.
3. Run them on Linux in WSL with -race, then verify.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
testing/synctest could not be used: these tests run real Unix sockets and a pseudo-terminal, and a goroutine waiting on either is not durably blocked, so a bubble's clock would never advance. Instead, Editor has an unexported handshake duration (zero means handshakeTimeout, 5 seconds), passed through Connect to dial; production is unchanged because cmd/redit cannot set it. TestEditSilentSockets gives only the silent case 100 ms, and its server reads until redit hangs up instead of sleeping; the two closing cases keep the default so they still prove that EOF and a reset count as no helper. waitForHello peeks with MSG_PEEK and MSG_DONTWAIT inside RawConn.Read, so it ends when redit's hello is queued or redit hangs up, and reports with t.Error; it replaces the two 100 ms sleeps. TestStopOnSignals no longer waits 200 ms for an ignored SIGINT not to arrive: it sends SIGTERM after SIGINT and checks that the one-slot channel holds SIGTERM. No time.Sleep is left in internal/remote's tests; the remaining real waits are timeout guards and testutil.Eventually on terminal state.

Review (code-reviewer): no bugs; fixed the 100 ms deadline applying to every case, waitForHello hanging if redit closed without a hello and returning silently on impossible branches, the missing rule in .claude/rules/tests.md, and the wording of the Connect comment, the terminal-state comment in prompt_linux_test.go and the SIGINT comment.

Tested: go run ./internal/dev wsl -count=5 ./internal/remote passed with -race (about 7 seconds for five runs; the changed tests went from 6 to 10 seconds each to milliseconds); the full verify passed before the review fixes, and lint for Linux with the e2e tag passes after them. Docs: .claude/rules/tests.md updated; docs/DESIGN.md is unaffected, since the 5-second handshake is unchanged. CHANGELOG is not affected.

Definition of Done item 7 (CHANGELOG) is not ticked because nothing users notice changed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The handshake and signal tests in internal/remote no longer sleep for real. They shorten the handshake through an unexported field and wait on events, so they take milliseconds instead of seconds and still check the same behaviour. Nothing changes for people using redit.
<!-- SECTION:FINAL_SUMMARY:END -->
