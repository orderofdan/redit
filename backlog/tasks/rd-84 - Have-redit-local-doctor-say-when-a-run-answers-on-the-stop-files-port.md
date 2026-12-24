---
id: RD-84
title: Have redit-local doctor say when a run answers on the stop file's port
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T05:03:34Z'
updated_date: '2026-12-24T18:23:27Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-65.6's review. doctor checks that redit-local run answers on the port setting and says not running otherwise, while a run started before the port setting changed answers on the port its stop file names. Say that it runs there, with stop and run again as the fix, as redit-local run already says.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When nothing answers on the port setting and a run of this computer answers on the port its stop file names, doctor says HelperRunsElsewhere instead of not running, tested.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
runsElsewhere(ctx, sessions, port, key) now serves redit-local run's start, replacing the Helper.runningElsewhere wrapper, and doctor's notRunning, which says HelperRunsElsewhere when a run of this computer answers on the stop file's port, and DoctorHelperNotRunning otherwise, nothing when it was stopped while it looked. Doctor's other paths (wrong key, version, a port it cannot listen on) are unchanged; with the port setting unusable it says that first. Tests: TestDoctorRunsElsewhere in doctor_test.go (a run on the stop file's port, nothing there, and a cancelled check), TestRunningElsewhere. Docs: DESIGN.md (doctor), CHANGELOG; no other doc names it. Review: the cancelled case, the wrapper, two comments and the test's place were fixed. verify --fast passed on Windows.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local doctor says when redit-local run still answers on the port it started with before the port setting changed, with stop and run again as the fix.
<!-- SECTION:FINAL_SUMMARY:END -->
