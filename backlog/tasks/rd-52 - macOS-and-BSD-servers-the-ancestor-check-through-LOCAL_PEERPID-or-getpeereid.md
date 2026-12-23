---
id: RD-52
title: 'macOS and BSD servers: the ancestor check through LOCAL_PEERPID or getpeereid'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:19Z'
updated_date: '2026-12-23T17:17:13Z'
labels: []
dependencies: []
---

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
Owner, 2026-12-22: build DRAFT-3 for macOS and FreeBSD, not OpenBSD or NetBSD. Research: docs/research/macos-freebsd-servers.md. Broken into the three subtasks.

2026-12-23: all three subtasks are done. redit runs on macOS and FreeBSD servers, finding its connection through LOCAL_PEERPID and the socket's cr_pid; setup installs the right one of six builds and uses each system's tools; CI tests redit's packages on FreeBSD, and a live edit on the owner's Mac passed. DoD items are met through the subtasks, which each went through verify, review and docs.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit works on macOS and FreeBSD servers as well as Linux ones (RD-52.1 to RD-52.3).
<!-- SECTION:FINAL_SUMMARY:END -->
