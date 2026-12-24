---
id: RD-67
title: Give each server a key of its own
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T05:50:54Z'
updated_date: '2026-12-24T08:33:02Z'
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
- [x] #1 setup makes and installs a key for each server, and a server's key passes the helper's handshake only as that server, tested.
- [x] #2 The helper names the server by the key that passed, not by the host the server sends, in every line and notification, tested.
- [x] #3 A decision record updates decision 0008, and DESIGN.md, PROTOCOL.md, SETTINGS.md and the README say how keys work now.
- [x] #4 A session under this computer's own key, which servers no longer hold, opens nothing and the helper says to run setup for that server again; redit-local stop and doctor still use that key (owner, 2026-12-24: no compatibility with the shared key), tested.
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
redit's challenge starts with its key's KeyID (RD-67.1). The helper keeps each server's own key in a servers folder beside this computer's key, named by its KeyID and holding the server's name, proves with the key the challenge names, and names the session's server by it; a session under this computer's own key, which servers no longer hold, opens nothing (owner, 2026-12-24: no compatibility with the shared key, the owner sets their server up again). This computer's key stays for redit-local stop and doctor. setup makes a key for each server, keeps it, and installs it at the server's usual key path.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Each server now has a key of its own, made by redit-local setup and kept on this computer, and redit-local names the server a session comes from by that key, so root on one server can no longer open files named as another. A server still holding this computer's key opens nothing until setup runs for it again. The owner needs to update redit-local on each computer and run redit-local setup once more for each server.
<!-- SECTION:FINAL_SUMMARY:END -->
