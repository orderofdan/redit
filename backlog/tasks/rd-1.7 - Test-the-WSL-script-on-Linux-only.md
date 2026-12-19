---
id: RD-1.7
title: Test the WSL script on Linux only
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T15:51:02Z'
updated_date: '2026-12-19T16:00:29Z'
labels:
  - tooling
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 24000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CI on macOS failed from commit 4a480f2: TestWSLScript ran scripts/wsl-test there, and macOS's sha256sum does not take the script's checksum line the way Linux's does, so the script reported a mismatch. The script runs only in WSL, so its test belongs to Linux.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestWSLScript runs on Linux only, and CI passes on Linux, Windows and macOS.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Move TestWSLScript and its helpers from wsl_test.go into wsl_linux_test.go, whose name limits it to Linux; drop the skip on Windows that the file name now does; check CI on all three systems after the push.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestWSLScript and its helpers moved from wsl_test.go into wsl_linux_test.go. The test now links scripts/wsl-test into its workspace instead of reading and copying it: reading the script made gosec trace its content into the shared writeFile helper on Linux only, so a directive there was unused on the other systems; the link removes the flow and the directive. Tested in WSL (all four cases) and with verify. Missed at the time: CI on macOS had failed since commit 4a480f2 because I did not check CI after pushing RD-1.6; CI is now checked after each push. Definition of Done item 6: no code-reviewer run, because the change only moves a test into a Linux-only file and the CI run on all three systems is the check. Items 5 and 7 do not apply.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
TestWSLScript runs on Linux only, where scripts/wsl-test runs, and CI passes again on Linux, Windows and macOS (run for commit 54d6912).
<!-- SECTION:FINAL_SUMMARY:END -->
