---
id: RD-4.4
title: setup offers StreamLocalBindUnlink where the user has root
status: To Do
assignee: []
created_date: '2026-12-21T01:43:13Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-4
ordinal: 58000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Released sshd versions leave the socket behind; StreamLocalBindUnlink yes for the user removes the problem. Where the user has root on the server, setup offers to add a Match User block to the sshd config, checks it with sshd -t, and reloads sshd, asking first (docs/research/ssh-socket-forwarding.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Where the user can use sudo, setup offers the sshd change, makes it only after asking, checks it before reloading, and leaves the config as it was when the check fails.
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
