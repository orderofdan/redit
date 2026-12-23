---
id: RD-52
title: 'macOS and BSD servers: the ancestor check through LOCAL_PEERPID or getpeereid'
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:19Z'
updated_date: '2026-12-23T02:50:01Z'
labels: []
dependencies: []
---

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
Owner, 2026-12-22: build DRAFT-3 for macOS and FreeBSD, not OpenBSD or NetBSD. Research: docs/research/macos-freebsd-servers.md. Broken into the three subtasks.
<!-- SECTION:NOTES:END -->
