---
id: RD-5
title: Release
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:54:54Z'
updated_date: '2026-12-25T17:37:31Z'
labels:
  - ci
milestone: m-4
dependencies: []
ordinal: 9000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Release binaries for all six targets with checksums, install instructions, and the owner's decision on publishing. Break into subtasks before starting.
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
Owner, 2026-12-22: releases are published by GitHub Actions when a tag is pushed, and the programs are unsigned, with install instructions for the macOS quarantine and Windows SmartScreen. Broken into RD-5.1 (dist all and checksums), RD-5.2 (the release workflow and its decision record), RD-5.3 (install instructions), RD-5.4 (setup downloading redit from a release, from DRAFT-15, which was archived; the owner decides first whether it is wanted) and RD-5.5 (the first release, tagged with the owner's go-ahead).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Releases are built and published by GitHub Actions from a tag, unsigned, with SHA256SUMS and one-line install scripts; 0.1.0, the first, was published on 2026-12-25.
<!-- SECTION:FINAL_SUMMARY:END -->
