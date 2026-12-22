---
id: RD-5.5
title: The first release
status: To Do
assignee: []
created_date: '2026-12-22T20:45:38Z'
updated_date: '2026-12-22T21:29:18Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 77000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tag v0.1.0 with the owner's go-ahead, check the release's files and checksums, install from it on this PC as the README says, and move CHANGELOG's Unreleased to the version.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 v0.1.0 is published, its checksums match, and the README's steps install it.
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
From RD-5.2's review: if the release workflow fails after gh release create made the release, as on a failed upload, a rerun fails because the release exists; delete that release first (gh release delete TAG), or delete the tag and push it again. Record what was done in this task.
<!-- SECTION:NOTES:END -->
