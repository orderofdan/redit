---
id: RD-22
title: >-
  A plain line for an editor_command that is a file you may not run, on macOS
  and Linux
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T02:03:43Z'
updated_date: '2026-12-22T03:21:03Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-18: a regular file without the execute bit as editor_command gives permission denied through EditorNotStarted; a line saying it is not a program you may run, with chmod +x or the editor's program, would be plainer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An editor_command that names a plain file the user may not run gives a pinned line naming chmod +x and editor_command, on macOS and Linux.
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
notAProgram takes LookPath's error; a plain file with a permission error is errNotRunnable, said by EditorNotRunnable; a test with a 0600 file on Unix (WSL, CI); the line pinned.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. notAProgram takes LookPath's error: a plain file with a permission error and no execute bit at all is errNotRunnable, said by EditorNotRunnable (chmod +x with the path quoted for the shell, or the editor's program in editor_command). Review (with RD-23): its should-fix taken: a file someone may run, or one on a drive mounted without exec, still gets EditorNotStarted with permission denied, since chmod +x would not help; the test now writes its files with explicit modes, 0600 and a group-only 0610, and checks both. Docs: SETTINGS (editor_command) and the CHANGELOG line of RD-18. Tests: TestLocateNotRunnable on macOS and Linux (WSL here, CI), the line pinned; verify passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
On macOS and Linux, an editor_command naming a file no one may run says so with chmod +x as the fix.
<!-- SECTION:FINAL_SUMMARY:END -->
