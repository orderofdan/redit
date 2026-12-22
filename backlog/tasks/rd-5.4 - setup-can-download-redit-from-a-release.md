---
id: RD-5.4
title: setup can download redit from a release
status: Done
assignee: []
created_date: '2026-12-22T20:45:38Z'
updated_date: '2026-12-22T21:53:07Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 76000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From DRAFT-15 and decision 0009: once releases exist, setup may download the redit for the server's processor from the project's GitHub releases, checked against the published checksum, instead of or besides the one built into redit-local. Ask the owner first whether it is wanted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner decides whether setup downloads redit; if so, setup checks the download against the release's checksum and never installs one that differs.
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
From RD-5.1's review: for setup to download redit, a release must also publish redit-linux-amd64 and redit-linux-arm64 with lines in SHA256SUMS; dist all removes both after embedding them today.

Owner, 2026-12-22: first yes as an option, then dropped after the point that a redit downloaded for the same release is the same file as the one inside redit-local, so the option would only matter with a smaller redit-local without it or a newer redit on servers, neither wanted. setup keeps installing the built-in copy (decision 0009). Nothing built; the criterion is met by the owner's decision.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Not built, by the owner's decision: setup keeps installing the redit built into redit-local, which is the same file a release would offer.
<!-- SECTION:FINAL_SUMMARY:END -->
