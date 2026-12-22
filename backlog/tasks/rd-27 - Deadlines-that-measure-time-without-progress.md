---
id: RD-27
title: Deadlines that measure time without progress
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T19:07:55Z'
updated_date: '2026-12-22T04:20:26Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-3.1 review and the merged DRAFT-10: the helper's 30-second wait for the open message, redit's 30-second fetch wait and the helper's 30-second send deadline were sized for one 8 MiB file and measured over the whole exchange. A full session is about 53 MiB of base64; on a home upload of 10 Mbit/s the content reply takes about 45 seconds and fails while data is still moving. Make the deadlines measure the time since the last bytes moved, so a stall still ends a session as soon as before.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A message that keeps moving takes as long as it needs, on both sides, while a connection that moves no bytes for the deadline still ends the wait.
- [x] #2 A signal still ends redit's wait at once.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. A small package internal/idle: Conn wraps a net.Conn; Wait(d) sets how long a read or write may go without moving a byte, extended before each read and each 64 KiB write chunk; Stop ends any wait at once until the next Wait. Tests in synctest with net.Pipe. 2. redit's connect and session use it for the handshake, the open, fetch and finish exchanges and the signal stop. 3. The helper's greet, sender and reply use it. 4. DESIGN (layout, the helper's deadlines), PROTOCOL's Timeouts section, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. A new package, internal/idle, wraps a net.Conn: Wait(d) lets each read and each 64 KiB chunk of a write go at most d without moving, extending the deadline before each read and each chunk; WaitWrites does that for writes only, for the helper's sender while another goroutine reads; Within(d) sets one deadline for a whole exchange of small messages; Stop ends every wait until the next Wait or Within; a write holds a lock across its chunks so frames never interleave. It is its own package because both programs need it and core and proto are pure. redit's session waits (the open, the fetch, the finish) and the helper's open wait and sends now count time without progress; both handshakes keep one deadline for all of it. testutil gained Slow (a connection that moves 64 KiB per wait), Handshaken and BigFiles, shared by both packages' tests. Tests: idle's unit tests (progress on reads and writes, Stop, Within against a trickle, WaitWrites leaving a read alone, writes kept together); TestHelperWaitsForProgress and TestExchangeWaitsForProgress move a 4 MiB file over many times each deadline and fail with the extension disabled; TestHelperDeadlines lets go of a stranger who sends a byte every 2.5 seconds at 10 seconds; TestShakeAfterSignal shows a signal before redit's handshake ends it at once (it took 5 seconds with the old order); AC2's wait for the reply is in TestExchangeWaitsForProgress, which cancels after the helper has read the fetch, and on Linux in TestEditSignalDuringFetch. Review, first pass: its bug fixed, the handshake had become an idle deadline, so a stranger trickling a byte every 9 seconds could hold the helper for hours; now Within on both sides, with a regression test; should-fixes done: shake registers its Stop after the deadline is set, the write lock, the docs' wording, the signal test, the shared test setup. Second pass, on the fixes: two blockers, both mine: TestWithin and TestWaitWritesLeavesReads had not reached the file because an edit script failed, and the shake order had no regression test; both added, with a test that writes stay together; should-fixes done: the trickle step folded into TestHelperDeadlines, the Stop comment, DESIGN's write sentence; nice-to-haves done: the shake comment, the wait count, Handshaken closing on failure, the frame comment. Not done: a test of redit's handshake against a helper that trickles, low risk since the socket is the user's own and Within is tested in idle. Docs: DESIGN (layout, the helper's and redit's deadlines), PROTOCOL (Timeouts), CHANGELOG. No output wording changed. Manual check for the owner: open 20 files of several MB each from a server over a slow home connection and apply; it should save rather than fail after 30 seconds. Tests passed here, in WSL with the end-to-end tests, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Session deadlines now count the time without progress, so a large multi-file edit over a slow link is not cut off while it still moves; the handshake keeps one deadline for all of it, so a stranger cannot hold a connection by trickling bytes.
<!-- SECTION:FINAL_SUMMARY:END -->
