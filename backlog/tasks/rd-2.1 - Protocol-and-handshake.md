---
id: RD-2.1
title: Protocol and handshake
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:13Z'
updated_date: '2026-12-19T14:37:58Z'
labels:
  - protocol
milestone: m-1
dependencies: []
parent_task_id: RD-2
ordinal: 10000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/proto: length-prefixed JSON messages with a protocol version, size limits, and the mutual HMAC-SHA256 handshake over two random challenges (decision 0003).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Both sides refuse to exchange file content before the handshake succeeds, and a wrong key fails on both sides with a plain message.
- [x] #2 Frames over the size limit, malformed JSON and unknown versions are refused with an error, never a panic.
- [x] #3 The parser has a fuzz target whose seed corpus runs in every test run.
- [x] #4 internal/proto imports nothing that touches the system, and has at least 90 percent coverage.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. internal/proto, pure: frames of a 4-byte big-endian length and a JSON body, with a 4 KiB limit during the handshake and a 64 MiB limit after it.
2. One Message type with a type field, decoded strictly with encoding/json/v2 (unknown fields, duplicates and bad UTF-8 refused) and checked per type: hello, challenge, proof, ready, error, and the M1 session messages open, opened, fetch, content and done.
3. Handshake: redit sends hello with the version and a 32-byte challenge; the helper answers with its challenge and an HMAC-SHA256 proof over both challenges under its role's label; redit checks it, sends its own proof, and the helper answers ready. A wrong key or another version is reported to the other side with an error message, so both sides fail with the same plain error. The version is read leniently from the first message, so a newer side can still be told about the mismatch. Content messages exist only on the Conn a successful handshake returns.
4. Tests for each criterion through an in-memory pipe, fuzz targets for frames and messages with seeds, 90 percent coverage.
5. docs/PROTOCOL.md describes the protocol; DESIGN points to it.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/proto: frame.go (4-byte big-endian length and JSON, 4 KiB limit during the handshake, 64 MiB after), message.go (one Message type decoded strictly with encoding/json/v2 and checked per type), handshake.go (HandshakeRedit, HandshakeHelper, Conn). The session messages open, opened, fetch, content and done are defined now because the protocol is written down from the start (docs/PROTOCOL.md) and AC1 needs content messages to refuse; RD-2.3 and RD-2.4 use them. Choices: the helper proves first and redit proves only after checking it, so redit sends nothing but its hello to a program without the key; each proof has a role label, so a proof cannot be sent back; the side that finds a wrong key or another version sends an error message first, so both sides report the same error; the first message's version is read leniently, so a newer side with other fields is still told. Randomness is passed in (crypto/rand.Reader outside tests), and timeouts are the programs' job through connection deadlines, so the package stays pure. No new dependency. Tested: handshake and session over in-memory pipes, wrong key on both sides, no content before the handshake (five cases), handshake frame limit, version mismatch both ways, failures, bad messages (19 cases), frames; fuzz targets FuzzDecode and FuzzHelperHandshake ran 20 s each with no finding; coverage 95.6 percent. One run of go test -cover failed once with its output cut off; 336 later runs, 30 with the race detector, all passed, so the cause is unknown. Created RD-1.5 for short fuzzing in the pre-push hook. Docs: docs/PROTOCOL.md (new), docs/DESIGN.md and CLAUDE.md point to it.

First review: 2 blockers, 4 bugs, 7 should-fix, 5 nice-to-have; all fixed. Fields a side may print hold only printable characters and codes are short words; an error from an unproved side loses its text; the helper's own proof check is tested with a wrong key and a reflected proof, with a fuzz seed that reaches it; errors this side causes say so and are not ErrBadMessage; ErrWrongKey reads 'redit and redit-local hold different keys' on both sides; a hello without a version is a bad message; a version error is read leniently; the unused bad-message code is gone; ErrClosed replaces EOF wording; sizes read as KiB and MiB; a message holds at most 40 MiB of files; a session frame over 4 KiB is tested; docs/PROTOCOL.md gained the silent close, why the helper's proof is safe to reveal, both deadlines, MiB units and the rule that a later version changes the labels.

Second review: 0 blockers, 1 bug, 5 should-fix, 5 nice-to-have; all fixed. The bug: a stranger could still get an escape sequence printed through the message type, which a reason named. Now the type is checked first, and every reason for a refused message is in redit's own words: the JSON library's error stays wrapped but out of the text, and no type, field name or size from the message is repeated. Fields of another type are refused. A version error naming this side's own version is a bad message, and the version test asserts version 2 exactly. The check uses unicode.IsPrint, so line separators and direction overrides are refused too. A FrameSizeError names only the limit, and one from this side's send says it is this side's. Shared test values and a frames helper moved to helpers_test.go, and Send errors in tests go through a channel. FuzzDecode also checks that no error text has characters that do not print.

The earlier flaky failure is explained: encoding/json/v2 words some errors differently from process to process on purpose (seen as 'cannot unmarshal' and 'unable to unmarshal'), and a test pinned that wording. Tests now check only redit's own text; 15 and then 10 separate processes passed. Recorded in CLAUDE.md (Gotchas) and .claude/rules/tests.md.

Final state: TestBadMessagesAreRefused has 28 cases; coverage 95.8 percent; FuzzDecode and FuzzHelperHandshake ran 30 s each without a finding. Docs updated: docs/PROTOCOL.md (new), docs/DESIGN.md (pointer, 8 MiB), CLAUDE.md (protocol pointer, json/v2 gotcha), .claude/rules/tests.md. Notes added to RD-2.2, RD-2.3 and RD-2.4 for what builds on this. Definition of Done item 5 does not apply: no file is written by this package. Item 7 does not apply: nothing a redit user sees changed yet.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
internal/proto implements redit's protocol (docs/PROTOCOL.md): frames of a 4-byte length and strict JSON, with a 4 KiB limit before the handshake and 64 MiB after; the mutual HMAC-SHA256 handshake, in which the helper proves first and redit proves only after checking it; and the session messages open, opened, fetch, content and done, which only a connection with a completed handshake can send. A wrong key or another version fails on both sides with the same plain error, and nothing a stranger sends can choose the text either side prints. Fuzz targets cover the parser and the helper's handshake. Nothing to try yet: RD-2.3 and RD-2.4 put it to use.
<!-- SECTION:FINAL_SUMMARY:END -->
