---
id: RD-92
title: Check whether overlayfs copy-up changes a file's inode
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T15:50:43Z'
updated_date: '2026-12-24T19:41:07Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-74's review, suspected: redit now compares the file it read with the file it opens for writing by device and inode. readOriginal reads a file without copying it up from an overlay's lower layer, while prepare opens it read-write, which copies it up. If st_dev or st_ino changes then, as may happen on an overlay whose layers are on different file systems without xino, every first apply of a file from a container image is asked about as replaced. Check in WSL in a user-namespace overlay (unshare -rm, kernel 5.11 or later) and record it in docs/research; if it changes, compare in a way that survives copy-up.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A research note says whether overlayfs copy-up changes a file's device or inode in the setups redit meets, tested in WSL, and DESIGN.md states the result.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Research: docs/research/overlayfs-identity.md (WSL, kernel 6.18.33.2, unshare -rm overlays on one and on different file systems with xino off, auto and on, and fuse-overlayfs 1.13; overlayfs source at Linux v6.18). Copy-up on the first read-write open keeps st_dev and st_ino ('constant st_dev/st_ino across copy up'), so an ordinary image file is not asked about as replaced. Two cases do change identity: a file with more than one name in the image (copy-up breaks the link), and a rootless overlay whose overlay inode was evicted after an earlier copy-up. Both end in redit's replaced question, which writes nothing without O, so the comparison stays as it is (no code change). Smaller findings, not acted on: the read-write open copies a file up even when the user then cancels; on layers across file systems with xino off a folder's inode can change after eviction, which would make the RD-91 folder check refuse rather than ask; kept records' device and inode do not survive an overlay remount, which only limits what the next run offers. Docs: DESIGN.md (one sentence), CLAUDE.md's list of research documents. Docs and research only; no code or test changed.

DoD 1 and 2 do not apply: research and docs only, which CI and the pre-push hook skip. DoD 7 (changelog): nothing users notice changed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Research found that container overlays keep a file's identity on its first write, so redit's replaced check does not fire falsely for ordinary image files; two rare cases end in its question, which writes nothing without O.
<!-- SECTION:FINAL_SUMMARY:END -->
