---
id: RD-2.4.4
title: 'The helper: redit-local run'
status: To Do
assignee: []
created_date: '2026-12-19T16:59:01Z'
updated_date: '2026-12-19T17:29:22Z'
labels:
  - local
milestone: m-1
dependencies: []
parent_task_id: RD-2.4
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
cmd/redit-local run listens on 127.0.0.1 only, on the configured port, runs the handshake for each connection, and serves its session: open writes the files and launches the editor, fetch returns their content, done deletes or keeps the folder. A port that is taken, or reserved by Windows for Hyper-V or WSL, gets a message that says so and names the fix.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The helper listens only on 127.0.0.1 and serves nothing before the handshake.
- [ ] #2 The helper listens on port 23348 by default, the port can be changed in the settings, and a taken or reserved port gets a message that says so and names the fix.
- [ ] #3 A session opened, fetched and finished through the helper works with a fake editor, and a stranger without the key is refused.
- [ ] #4 A saved or unchanged session deletes its folder; a cancelled or failed one keeps it and the message names its path.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the RD-2.4.2 review: Session.Write and Read take an index; pass only the helper's own indexes, never one taken from a message. Deciding to keep or delete a session's folder, and naming its path, is this task's.

From the RD-2.4.2 review: when the helper runs RemoveOld, it must skip session folders it still has open, so a session left open for more than 14 days keeps its edited copy.
<!-- SECTION:NOTES:END -->
