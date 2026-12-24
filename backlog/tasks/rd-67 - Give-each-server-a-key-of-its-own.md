---
id: RD-67
title: Give each server a key of its own
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-24T05:50:54Z'
updated_date: '2026-12-24T07:04:14Z'
labels: []
dependencies: []
ordinal: 100000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's choice, 2026-12-24, from the outside review of 2026-12-23. Every server set up for this computer holds the same key (decision 0008), so root on one server can open a session that names another server as its host, and the owner edits believing it is that server. With a key per server, the helper knows which server's key passed the handshake and names that server itself, ignoring the host the message claims, and one server's key can be replaced or removed alone. setup makes a key for the server it sets up and installs it as the server's key file; servers set up before move over at their next setup; doctor and stop keep working. Needs a decision record that updates decision 0008, and research on how the helper finds which key a handshake used (one handshake per key, or a key name sent before the proof).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 setup makes and installs a key for each server, and a server's key passes the helper's handshake only as that server, tested.
- [ ] #2 The helper names the server by the key that passed, not by the host the server sends, in every line and notification, tested.
- [ ] #3 A server set up with the old shared key keeps working until its next setup, which moves it to its own key, tested.
- [ ] #4 A decision record updates decision 0008, and DESIGN.md, PROTOCOL.md, SETTINGS.md and the README say how keys work now.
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

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
redit sends a fingerprint of its key in hello (the first 8 bytes of its SHA-256, as hex); the helper looks the key up by it: this computer's key for no fingerprint or its own, which servers not yet set up again and redit-local stop and doctor use, or a server's key kept in a servers folder beside this computer's key, named by its fingerprint and holding the server's name, which the helper then shows instead of the host the server sends. setup makes a key for each server and installs it at the server's usual key path. No protocol version change: a hello without the field is the old redit.
<!-- SECTION:PLAN:END -->
