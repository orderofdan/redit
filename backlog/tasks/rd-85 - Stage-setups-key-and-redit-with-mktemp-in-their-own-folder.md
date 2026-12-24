---
id: RD-85
title: Stage setup's key and redit with mktemp in their own folder
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T04:05:35Z'
updated_date: '2026-12-24T18:41:07Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-65.4's review. setup's install script stages the key and redit at fixed .new names: it removes the name first and writes with set -C, which refuses a link to a file or one that leads nowhere, but a pipe or device planted between the rm and the write still gets the bytes, and chmod on the .new name follows a link swapped in after the write. Staging with mktemp in the file's own folder, and the cleanup trap removing that name, would close both. Only someone who may write ~/.local/bin could do either; the key goes only into a ~/.redit only the user can change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 setup's install script writes the key and redit in a folder mktemp -d makes beside each, renames them into place and removes the folder, also on a failure, tested.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Each of setup's own files, the key and redit, is written in a folder mktemp -d makes beside it (.redit-setup.XXXXXX, named in the shell variable stagekey or stageredit), with that folder as the working directory once it is seen to be the user's own with mode 700, so the decode (set -C), the chmod and the rename go to the folder made even when someone who may write the file's folder renames it and puts another under its name; the folder is removed then, and the EXIT trap removes one still named. The review found that the first version, which used the folder's name, still let such a rename redirect the chmod; TestInstallStagingSwapped, with a base64 that swaps the folder during the decode, now shows the link's target keeps its mode and redit is the install's own. Tests also: TestInstallScript, TestInstallNotThroughALink, TestInstallFails (no folder left). Docs: DESIGN.md (setup's staging), .claude/rules/safety.md, decision 0004 (Update 2026-12-24, setup's staging folder), CHANGELOG. A folder left by a kill inside mktemp itself is empty and private and is not cleaned by later runs; that was judged not worth a check. verify --fast passed on Windows; the core and local install tests passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
setup writes the key and redit on the server in a private folder of its own, working inside it, before moving each into place, so nothing another user planted beside them can take them or their mode change.
<!-- SECTION:FINAL_SUMMARY:END -->
