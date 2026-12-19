---
id: RD-2.1
title: Protocol and handshake
status: To Do
assignee: []
created_date: '2026-12-19T01:55:13Z'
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
- [ ] #1 Both sides refuse to exchange file content before the handshake succeeds, and a wrong key fails on both sides with a plain message.
- [ ] #2 Frames over the size limit, malformed JSON and unknown versions are refused with an error, never a panic.
- [ ] #3 The parser has a fuzz target whose seed corpus runs in every test run.
- [ ] #4 internal/proto imports nothing that touches the system, and has at least 90 percent coverage.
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
