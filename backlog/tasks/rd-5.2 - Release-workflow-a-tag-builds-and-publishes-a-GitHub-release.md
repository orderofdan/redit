---
id: RD-5.2
title: 'Release workflow: a tag builds and publishes a GitHub release'
status: To Do
assignee: []
created_date: '2026-12-22T20:45:36Z'
updated_date: '2026-12-22T21:12:10Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 74000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner, 2026-12-22: releases are made by GitHub Actions when a tag such as v0.1.0 is pushed: verify, dist all, then a GitHub release with the six programs and SHA256SUMS. Unsigned (owner, 2026-12-22). A decision record says why.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pushing a tag vX.Y.Z runs verify and publishes a release holding the six programs and SHA256SUMS; a test keeps the workflow's targets equal to dist's.
- [ ] #2 A decision record covers publishing through GitHub Actions on a tag, unsigned.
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
From RD-5.1's review: upload the files releaseTargets names and SHA256SUMS, not dist/*, since a local dist/ can hold other builds; a test keeps the workflow's list equal to releaseTargets.

From RD-5.6's review: after dist all on the tag, run the linux-amd64 redit-local's version and fail unless it says Version: redit-local X.Y.Z for the pushed tag, which catches a checkout without the tag, a changed tree, or VCS stamping turned off; nothing else tests stamping from a real tag.
<!-- SECTION:NOTES:END -->
