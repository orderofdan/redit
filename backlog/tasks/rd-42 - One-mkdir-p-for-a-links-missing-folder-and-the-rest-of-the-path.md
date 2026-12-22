---
id: RD-42
title: One mkdir -p for a link's missing folder and the rest of the path
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T10:39:52Z'
updated_date: '2026-12-22T18:31:11Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-37: for broken/sub/new.conf, the line suggests mkdir -p for the link's target only, and the next run refuses broken/sub; suggest the target together with the rest of the new file's folder.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 For a new file whose folder is under a link to a folder that does not exist, the line's mkdir -p makes the link's target and the rest of the new file's folder in one step.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
remote: the folder to make is the link's target joined with the rest of the file's folder as typed, or the target alone when that rest holds a ..; output.LinkInPathBroken takes it apart from the target; pins and refused-files cases.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. core.FolderToMake gives what a new file's mkdir -p must make when its folder goes through a link to a missing target: the target with the rest of the folder after the link, cleaned, or as typed when the rest holds a .., since the system takes each part in turn; LinkInPathBroken takes it beside the target and says create what is missing with that one mkdir -p. Checked in WSL with GNU mkdir: mkdir -p t/sub/.. makes t and t/sub, and mkdir -p u/../x makes u and x, as the system resolves them. Review: its bug fixed, the first version gave the target alone whenever the rest held a .., which was enough only when every part after the link is ..; broken/sub/../new.conf and broken/../x/new.conf now give the path as typed, with refused-files cases. Should-fixes done: the rule is pure and in core with a table test that runs on every system (slashes, a doubled slash, .., a relative target, none), these notes. Nice-to-haves done: the line says create what is missing, the doc comment. Docs: DESIGN, CHANGELOG. Tests passed here, in WSL, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A new file under a link to a missing folder gets one mkdir -p that makes everything missing, the link's target and the rest of the path.
<!-- SECTION:FINAL_SUMMARY:END -->
