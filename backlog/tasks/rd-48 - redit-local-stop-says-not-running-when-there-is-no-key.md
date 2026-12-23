---
id: RD-48
title: redit-local stop says not running when there is no key
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T22:44:15Z'
updated_date: '2026-12-23T00:58:47Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seen on the owner's Mac on 2026-12-22: redit-local stop on a computer with no key yet says the key is missing and exits 1. No redit-local run can start without the key, so none is running; stop could say Not running, as it does when nothing answers on the port, and exit as it does then.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local stop on a computer with no key yet says Not running, as when nothing answers on the port, and exits 0; with no key but something answering on the port, it says the key problem as before.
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
RunStop: when the key file is missing, look whether anything answers on the port (dialHelper); nothing gives StopNotRunning, something gives the key problem. Test both; CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. RunStop keeps a missing key file aside instead of failing; run then asks whether anything answers on the port: nothing gives the usual Not running and exit 0, something gives the missing-key problem as before. Seen on the owner's Mac. Tests: TestMainStopNoKey through Main with the real places and the key file removed, and TestStopNoKey for both cases against a running helper. Review: its blocker fixed, the test through RunStop; should-fixes done: the changelog folded into the stop entry, as stop is unreleased; the dial reuses gone, which closes what it opens; the comment reworded. Docs: DESIGN, CHANGELOG.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local stop on a computer with no key yet says Not running and exits 0 when nothing answers on the port.
<!-- SECTION:FINAL_SUMMARY:END -->
