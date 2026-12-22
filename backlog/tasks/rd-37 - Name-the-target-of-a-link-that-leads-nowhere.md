---
id: RD-37
title: Name the target of a link that leads nowhere
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T10:03:42Z'
updated_date: '2026-12-22T10:42:04Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-35: BrokenLink and LinkInPathBroken say to create what the link leads to, without saying what that is; over SSH the user must run readlink. Name the target from os.Readlink in the line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A link to nowhere, as the file or as a part of a new file's path, is said with where it leads, a relative target made whole from the link's folder, and for a folder the mkdir -p command that makes it.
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
remote: linkTarget(link) from os.Readlink, joined to the link's folder as typed when relative, or empty when unreadable; output BrokenLink(file, target) and LinkInPathBroken(file, link, target) name it, falling back to today's words for an empty target; pins and refused-files cases.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. linkTarget follows a link that leads nowhere to the name that is not there, as the system does: each relative target is put after its own link's folder as typed, and resolved takes the longest part of that which exists through its links to its real place before cleaning the rest, which does not exist and so holds no link. BrokenLink and LinkInPathBroken name the target, the latter with the mkdir -p that creates the folder, and fall back to their earlier words when the target is empty. Review: its bug fixed, the first version joined and cleaned the target by text, so a relative ../ link inside a folder reached through another link named, and suggested mkdir -p for, a folder in the wrong place; the linked-folder case fails without the fix. Should-fixes done: cases for a relative link in a chain, a link in a linked folder, a relative and a chained link as the file; a target with a character a terminal would act on is not printed, the line falls back to its earlier words (whoever made the link chose that text). Nice-to-haves done: the comment on when the target is empty; create, not make, the folder. One mkdir -p for the target and the rest of the path is DRAFT-36. Docs: DESIGN, CHANGELOG. Tests passed in WSL and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A link that leads nowhere is said with where it leads, found as the system finds it, with the mkdir -p that creates a missing folder; a target a terminal would act on is not printed.
<!-- SECTION:FINAL_SUMMARY:END -->
