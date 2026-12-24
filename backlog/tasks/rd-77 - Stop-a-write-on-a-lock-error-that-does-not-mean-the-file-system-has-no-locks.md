---
id: RD-77
title: Stop a write on a lock error that does not mean the file system has no locks
status: To Do
assignee: []
created_date: '2026-12-24T15:00:50Z'
labels: []
dependencies: []
ordinal: 113000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (an earlier finding). lockTarget (internal/remote/write.go) takes every flock error except EWOULDBLOCK as a file system without locks and writes without one. Only the errors that mean locks are not supported there, such as ENOLCK or EOPNOTSUPP, should; any other should stop the write with the edited copy kept. Research which errors flock gives on NFS, CIFS, FUSE and the other file systems redit meets, on Linux, macOS and FreeBSD, before choosing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A research note in docs/research says which flock errors mean no locks on Linux, macOS and FreeBSD, with sources.
- [ ] #2 lockTarget writes without a lock only for those errors; any other stops the write, writes nothing and keeps the edited copy, with a problem line pinned by a test.
- [ ] #3 DESIGN.md, safety.md and SECURITY.md say which file systems are written without a lock.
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
