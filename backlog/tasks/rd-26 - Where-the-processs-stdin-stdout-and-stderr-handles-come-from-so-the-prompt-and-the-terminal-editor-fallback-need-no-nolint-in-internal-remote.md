---
id: RD-26
title: >-
  Where the process's stdin, stdout and stderr handles come from, so the prompt
  and the terminal-editor fallback need no nolint in internal/remote
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T02:03:04Z'
updated_date: '2026-12-22T03:43:26Z'
labels: []
dependencies: []
---

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/remote takes no os.Stdin, os.Stdout or os.Stderr and needs no forbidigo nolint for them.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Checked 2026-12-21 and closed without code: already done by earlier work. internal/remote has no forbidigo nolint and names none of os.Stdin, os.Stdout or os.Stderr: problems go to output.Errors(), the output package's standard error; the prompt reads and writes /dev/tty, which Main opens, because a caller such as git may have taken standard input; and the terminal-editor fallback replaces redit with syscall.Exec, so it inherits the process's handles without naming them. The only exclusion for the standard handles in .golangci.yml is the test binary acting as the fake editor. Docs: none affected.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Already done: internal/remote names no standard handle and needs no nolint for them.
<!-- SECTION:FINAL_SUMMARY:END -->
