---
id: RD-2.2
title: 'Core decisions: compare, repair and editor arguments'
status: To Do
assignee: []
created_date: '2026-12-19T01:55:13Z'
updated_date: '2026-12-19T14:29:47Z'
labels:
  - core
milestone: m-1
dependencies: []
parent_task_id: RD-2
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/core: decide changed or unchanged, repair CRLF and byte-order marks the editor added, parse editor arguments (several files, --, +NUMBER), refuse binary and oversized files, and make safe file names for Windows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Identical content is reported as unchanged and is never written.
- [ ] #2 CRLF is turned back into LF only when the original had no carriage returns, and an added BOM is removed only when the original had none, and the result says what was repaired.
- [ ] #3 Arguments --, +NUMBER and several files are parsed as sudoedit, visudo, systemctl and less pass them.
- [ ] #4 Files with a NUL byte or over 8 MB are refused with the reason.
- [ ] #5 Windows-reserved names and characters are made safe while keeping the name recognisable.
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
The size limit is MaxFileSize in internal/proto, 8 MiB (8 << 20); the criterion's 8 MB means that. Reuse the constant rather than defining it again.
<!-- SECTION:NOTES:END -->
