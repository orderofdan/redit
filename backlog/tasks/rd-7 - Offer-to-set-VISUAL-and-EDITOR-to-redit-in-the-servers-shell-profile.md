---
id: RD-7
title: Offer to set VISUAL and EDITOR to redit in the server's shell profile
status: To Do
assignee: []
created_date: '2026-12-19T20:01:18Z'
updated_date: '2026-12-19T23:10:05Z'
labels: []
dependencies:
  - RD-9
ordinal: 34000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
DESIGN says setup offers to set VISUAL and EDITOR to ~/.local/bin/redit in the server's shell profile, so git, crontab and sudoedit open files in redit. RD-2.5.4 does not do it yet. setup lists it as one more change, asks, writes a marked block like the SSH config's, and a second run changes nothing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 setup offers to set VISUAL and EDITOR in the server's shell profile, writes them only when asked, and changes nothing on a second run.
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
Owner's decision (2026-12-19): build the terminal-editor fallback first (RD-9), so that a server with EDITOR set to redit still lets git, crontab -e and sudoedit work when no redit-local answers. Then setup can set EDITOR always.
<!-- SECTION:NOTES:END -->
