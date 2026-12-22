---
id: DRAFT-30
title: doctor checks /usr/local/bin/redit against the redit it installs
status: Draft
assignee: []
created_date: '2026-12-22T04:29:29Z'
updated_date: '2026-12-22T09:00:12Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-28: when /usr/local/bin/redit exists on the server, redit-local doctor HOST could compare it with the redit it carries and say it is out of date or different, which catches a stale copy and a tampered one.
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
From the review of RD-31: redit-local setup could also notice, after it installs redit, a /usr/local/bin/redit that differs, and give the sudo install line then.
<!-- SECTION:NOTES:END -->
