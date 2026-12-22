---
id: RD-14
title: setup's Done line mentions redit-local ssh after writing the Match form
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T00:20:18Z'
updated_date: '2026-12-22T01:10:15Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
After setup writes its lines in the Match form, its Done line says only to connect with ssh HOST; it could also name redit-local ssh HOST, which gives each connection its own socket (seen in the live check of RD-4.5.3).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When setup's lines for the host are in the Match form, its Done line also names redit-local ssh HOST; with the Host form it says what it said before.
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
SetupDone takes whether the lines are the Match form; configChange keeps the form planConfig chose; pin both wordings; check the setup tests.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. SetupDone takes whether setup's lines are in the Match form (configChange.tagged, the form planConfig chose) and then adds a sentence of its own: Connecting with redit-local ssh HOST instead gives each connection a socket of its own. With the Host form it says what it said before. Review: no blockers or bugs; its should-fix was taken, the first wording put an or-clause inside a list of three steps, hard to follow by ear, so it became a sentence of its own; redit-local ssh is now described with one phrase in both SetupDone and LocalUsage (ownSocket); TestSetupDoneWithMatchForm covers a config already in the Match form with another change agreed; the end-to-end test reads the config on a line of its own. Tests: output pins both wordings; TestSetupTaggedConfig checks the Done line after writing either form; wantAllDone in the Linux tests takes the form, and the end-to-end test expects the Match form's line with Ubuntu's ssh 9.6; verify and WSL passed. Docs: only CHANGELOG.md (the redit-local ssh entry says setup names it in its last line); no doc quotes setup's last line.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
After setup writes its lines in the Match form, its Done line adds: Connecting with redit-local ssh HOST instead gives each connection a socket of its own.
<!-- SECTION:FINAL_SUMMARY:END -->
