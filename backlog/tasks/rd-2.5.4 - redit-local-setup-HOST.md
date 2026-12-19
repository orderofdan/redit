---
id: RD-2.5.4
title: redit-local setup HOST
status: To Do
assignee: []
created_date: '2026-12-19T18:51:21Z'
updated_date: '2026-12-19T19:13:42Z'
labels: []
dependencies: []
parent_task_id: RD-2.5
ordinal: 33000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Creates this computer's key when there is none (32 random bytes, 64 hexadecimal digits, readable only by the user: an access list on Windows, 0600 elsewhere), probes the server, lists each change to the SSH config and the server and asks before each, makes the approved ones, and says what it did. A second run finds nothing to change and says so. A key of the same name on the server that differs is replaced only after asking.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Setup shows each change and asks before making it; a change the user declines is not made.
- [ ] #2 Running setup twice changes nothing the second time.
- [ ] #3 A redit-local built by go run ./internal/dev dist holds redit for both Linux processors, which setup installs; checked by a test or a recorded size and run.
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
From the RD-2.5.2 review: after writing the SSH config, run ssh -G HOST and check that the RemoteForward line is there, so a config ssh cannot read is reported, the earlier config is put back, and setup does not report success. Errors from core to word in output: ErrBadHost, ErrBadSocketPath, ErrLongSocketPath, ErrBrokenBlock, ErrConfigEncoding.
<!-- SECTION:NOTES:END -->
