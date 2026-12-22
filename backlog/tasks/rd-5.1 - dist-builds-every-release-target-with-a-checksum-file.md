---
id: RD-5.1
title: dist builds every release target with a checksum file
status: To Do
assignee: []
created_date: '2026-12-22T20:45:36Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 73000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
go run ./internal/dev dist all builds redit-local for windows, darwin and linux on amd64 and arm64, each with both redits inside, named redit-local-OS-ARCH (.exe on Windows), and writes SHA256SUMS beside them in the format sha256sum -c reads.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 dist all writes the six programs and SHA256SUMS, which sha256sum -c accepts, and each program reports the version it was built from.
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
