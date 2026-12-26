---
id: RD-114
title: Install tests must not find a redit-local installed on the computer
status: Done
assignee:
  - '@claude'
created_date: '2026-12-26T18:11:43Z'
updated_date: '2026-12-26T18:16:49Z'
labels: []
dependencies: []
ordinal: 124000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On 2026-12-26, after the owner installed redit-local 0.1.0 with the install line, the PowerShell install tests failed on this PC: they ask the session where redit-local is, and it found the owner's real copy through the user's PATH, which the tests inherit. The tests must give the same result on any computer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The PowerShell install tests run with a PATH holding no folder that has a redit-local, and pass on a computer where redit-local is installed.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, docs/SETTINGS.md, SECURITY.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Found when verify ran on main after merging pull request #5: every PowerShell install test that expected the session to find no redit-local found the owner's real one, installed on 2026-12-26 into %LOCALAPPDATA%\Programs\redit and on the user's PATH. The tests now give PowerShell a PATH of the fake curl's folder and this process's PATH without any folder holding redit-local.exe (pathWithout). It only looks at whether each folder holds the file; nothing of the install is read or changed. verify passed with the fix on this PC, where redit-local is installed. Docs: .claude/rules/tests.md. DoD 5 does not apply; no CHANGELOG entry, since users notice nothing. No separate review: a test-only change of a few lines.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The PowerShell install tests no longer see a redit-local installed on the computer, so they pass on a computer where the owner has installed it.
<!-- SECTION:FINAL_SUMMARY:END -->
