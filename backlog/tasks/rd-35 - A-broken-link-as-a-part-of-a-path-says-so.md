---
id: RD-35
title: A broken link as a part of a path says so
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T08:44:35Z'
updated_date: '2026-12-22T10:09:09Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-30: a path whose part is a link that leads nowhere gives ENOENT and reaches MissingFolder, which suggests mkdir -p on the link, a command that fails. Say that the part is a link that leads nowhere instead.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A new file whose path goes through a link that leads nowhere is refused with a line that names the link, not one that suggests mkdir -p.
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
One walker over a path as typed, shared by notFolderIn and a new brokenLinkIn; newFileProblem asks brokenLinkIn before MissingFolder; output.LinkInPathBroken; pinned line and a refused-files case.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. One walker over a path as typed, firstPart, serves notFolderIn and the new brokenLinkIn (a part that is a link, through isLink, and whose target is not there); newFileProblem names such a link with LinkInPathBroken, worded as BrokenLink is, before MissingFolder. Review: its bug fixed, older than this task but in its criterion: a new file's folder came from filepath.Dir, which cleans broken/../new.conf to the folder that holds broken, while the system resolves the link first, so such a file opened as new and failed at apply with a folder said to be missing that exists; folderOf now takes the folder as typed, in newFileProblem, sameFolder and create's FolderGoneError, and the two .. cases fail without it. Should-fixes done: the comment on firstPart, brokenLinkIn called once, isLink reused, wording parallel to BrokenLink, tests for a chain of links, a deeper folder, a relative link, a good link to a missing folder and the .. cases, the changelog. A new name ending in a slash is now refused as a folder rather than created. Naming the link's target is DRAFT-35. gosec's taint analysis began flagging os.Stat and os.Lstat in isSelf and isLink, code this task did not change, once the package's call graph changed; their nolints give the reason: each looks only at the file the user named or the fallback editor's path. Docs: DESIGN, CHANGELOG. Tests passed in WSL and verify.

Correction: the draft for naming a link's target is DRAFT-34; Backlog.md reused the number.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A new file whose path goes through a link to a folder that does not exist is refused with a line that names the link; a new file's folder is taken as typed, so a link before .. is resolved as the system does.
<!-- SECTION:FINAL_SUMMARY:END -->
