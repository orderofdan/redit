---
id: DRAFT-9
title: Offer to restore an interrupted write on the next run
status: Draft
assignee: []
created_date: '2026-12-19T15:33:18Z'
updated_date: '2026-12-19T15:41:49Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When a write fails partway, redit keeps the original in its copies folder and prints the cp command that puts it back (RD-2.3.2). DESIGN's first version said the next redit run reports such a copy and offers to restore it. Decide whether to add that, how redit finds copies that belong to an interrupted write rather than a finished one, and when old copies are removed.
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
From the RD-2.3.2 review: a copy that could not be deleted after a finished write looks like one from a failed write; offering to restore it would undo a finished edit. Mark copies from failed writes (for example by renaming them) before offering any restore.
<!-- SECTION:NOTES:END -->
