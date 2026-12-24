---
id: RD-64
title: Bound the memory a server can make the helper hold
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T00:22:49Z'
updated_date: '2026-12-24T02:59:03Z'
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
- [x] #1 A frame's memory grows as its bytes arrive rather than from its length, and every message from redit after its files is at most 4 KiB, tested.
- [x] #2 A message larger than 4 KiB is read only while one of eight places is free; one more is read and dropped and redit is told the helper was full, which redit says; a small message such as redit-local stop's never waits, tested.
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
After the handshake, the helper reads redit's open (or stop) message through proto's ReceiveAdmitted: the length first, and for a body larger than SmallFrame, one of maxOpening (8) places, taken without waiting; with none free the body is read and dropped, which holds nothing and leaves redit not stuck writing, and the helper sends the error code opening-full, which redit says as HelperBusy. Later messages from redit go through ReceiveSmall (4 KiB). readFrame lets the body grow as it arrives. No cap on connections in the handshake, which end within 10 s and hold 4 KiB.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built as planned. Only redit's open message carries files, so the helper reads messages after it with proto.Conn.ReceiveSmall, at most proto.SmallFrame (4 KiB, the handshake's limit too); the large ones are bounded by maxOpening, four, so a server holding the key can make the helper hold about four 64 MiB messages rather than one per connection, and the 30-second open deadline starts once a place is free. readFrame reads the body through io.ReadAll of a LimitReader, which grows with what arrives (at most about twice what arrived, as a slice grows), and a cut-short frame is still ErrClosed. Connections past maxConnections are closed before the handshake, as nothing may be sent before it; redit then sees no helper and falls back, which only a flood of connections causes. The criteria were reworded to what was built. Tests: proto TestReceiveSmall and TestFrameGrowsAsItArrives (sequential, counting the process's allocation; fails with the old allocation, checked); local TestPlaceToOpen (synctest: every place taken, redit hears busy after openTimeout, a freed place is given) and TestHelperConnectionsAtOnce (64 real connections, the 65th closed); remote TestOpenProblemReported; output's pinned HelperBusy line. Docs: PROTOCOL.md (frame sizes after the handshake, the busy code), DESIGN.md (the limits and redit's line), CHANGELOG.md.

Review: one blocker, three bugs, four should-fixes; the design changed with them. The blocker: the busy reply never reached redit, as the handshake's absolute deadline was still set when it was sent; the reply now goes out after the open deadline (raw.Wait) and after the dropped message is read through, and TestGreetWhenOpeningFull checks redit hears it through greet on an idle.Conn. The bugs: waiting for a reading place made redit-local stop and every session wait behind anyone trickling a large message, and the 64-connection cap counted connections in the handshake, which a local program without the key could fill; both are gone: a place is needed only for a message whose length is above 4 KiB, taken without waiting, so a stop never needs one, and handshake connections are not counted. The third bug, a busy reply lost to a reset when the helper closes with redit's frame unread, cannot happen now, as the helper reads the whole frame before it answers. Should-fixes: placeToOpen's 30-second wait is gone with it; the code is opening-full, not busy, which TypeBusy already means for stop; the changelog line is plain. The criteria were reworded to what was built; the description's 'refuse more with a line the server prints' is met by redit's line, and the helper says nothing of a refusal, documented in DESIGN.md, since a flood of them would be a flood of lines. Left as nice-to-haves: io.ReadAll's doubling copies for legitimate large frames, and a message over 4 KiB after open counting as a dropped connection. Tests now: proto TestReceiveAdmitted (a refused large message is read through and the next small one arrives; admit is asked only for the large one), TestReceiveSmall, TestFrameGrowsAsItArrives; local TestGreetWhenOpeningFull (open refused with every place taken, redit hears opening-full, the places unchanged; stop let in). The first version's TestPlaceToOpen and TestHelperConnectionsAtOnce went with what they tested.

Second review: no blockers; applied: the session sets open.Files to nil once its copies are written, so a running session holds no message and DESIGN.md's bound of about eight large messages holds; TestGreetGivesPlacesBack checks a place comes back after a large open read whole and after one cut short; HelperBusy reads 'redit-local was busy receiving other sessions' files', the changelog says redit says so, DESIGN.md says what a run of these lines means, and PROTOCOL.md says 'file content'. Retitled to what was built: no connection is capped. Covered elsewhere: an Accept error from running out of file handles still stops the helper; RD-65.6 retries temporary Accept errors. Not tested at the helper's level, with the reason: a message over 4 KiB after open; answer calls ReceiveSmall, whose limit TestReceiveSmall pins, and the session then ends as a dropped connection does, keeping its copies. A note on the first paragraph of these notes: it describes the first version (four places that waited, a cap of 64 connections), which the review replaced, as the paragraph after it says.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A server that holds this computer's key can no longer make redit-local hold a large message for every connection: the helper receives at most eight sessions' files at a time, reads and drops a ninth large message, holding nothing, and redit says the helper was busy; every later message of a session is at most 4 KiB, a message's memory grows only as its bytes arrive, and a session lets its message go once its copies are written. redit-local stop and other small messages never wait. Tested in proto and local, in WSL too; nothing for the owner to check by hand beyond ordinary edits.
<!-- SECTION:FINAL_SUMMARY:END -->
