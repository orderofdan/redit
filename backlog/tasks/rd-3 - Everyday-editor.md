---
id: RD-3
title: Everyday editor
status: Done
assignee: []
created_date: '2026-12-19T01:54:53Z'
updated_date: '2026-12-20T22:41:22Z'
labels:
  - remote
milestone: m-2
dependencies: []
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit as the server's EDITOR for git, crontab, systemctl edit and visudo; several files; +NUMBER; root-run programs through SUDO_UID; the conflict check; line-ending repair messages; choosing among several sockets with the ancestor check; stale sockets; redit-local doctor. Break into subtasks before starting.
<!-- SECTION:DESCRIPTION:END -->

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
2026-12-19: the terminal-editor fallback is done in RD-9, brought forward by the owner. For root-run programs through SUDO_UID: Connect reports a key problem before ErrNoHelper, so when redit runs as root and reads the SUDO_UID user's key, a key it cannot use as root (KeyNotYours) would stop sudo visudo instead of falling back. Decide how that case falls back when building it (from the RD-9 review).

2026-12-20: broken into RD-3.1 to RD-3.8. The line-ending repair messages were built in M1 (output.Saved names each repair), so no subtask is needed for them.

2026-12-20: M2 is done. RD-3.1 to RD-3.9 are done, each checked live on the owner's server (orderofdan.me) with the owner's go-ahead, and the server carries the final build.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
M2, the everyday editor: several files with all-or-nothing writes, the conflict question, +NUMBER to Notepad++, stale sockets removed, this connection's socket found by the ancestor check, sudo through SUDO_UID, git, crontab, visudo and systemctl edit as callers, callers' copies named by their real files, and redit-local doctor.
<!-- SECTION:FINAL_SUMMARY:END -->
