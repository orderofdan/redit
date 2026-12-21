---
id: RD-4.5
title: 'redit-local ssh HOST: a fresh socket name per connection'
status: Done
assignee: []
created_date: '2026-12-21T01:43:13Z'
updated_date: '2026-12-21T23:38:11Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4
ordinal: 59000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
For servers whose sshd cannot be changed, redit-local ssh HOST runs ssh with a socket name of its own for this connection, so stale sockets never block a forward (docs/research/ssh-socket-forwarding.md, design C).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local ssh HOST connects with a socket name unique to the connection, and redit on the server finds it.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Done through RD-4.5.1 (redit finds one connection's socket), RD-4.5.2 (setup's Match form, decision 0014, the owner's choice) and RD-4.5.3 (redit-local ssh). Each has its tests, review and docs in its notes.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local ssh HOST gives each connection its own socket on the server, which redit finds with the computer's key, and setup writes its lines so such connections skip the fixed forward. Try after running setup again: redit-local ssh HOST.
<!-- SECTION:FINAL_SUMMARY:END -->
