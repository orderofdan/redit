---
id: RD-115
title: 'Accept setup''s forward wherever ssh finds it (pull request #5)'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-26T18:16:49Z'
updated_date: '2026-12-26T18:17:00Z'
labels: []
dependencies: []
ordinal: 125000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
An outside contributor's change, from issue #4 and pull request #5 (2026-12-26): setup and doctor accept setup's SSH config lines wherever ssh finds them, such as in a file ~/.ssh/config includes or in one block for several servers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Merged after review, with CI passing and macOS checked.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, docs/SETTINGS.md, SECURITY.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Issue #4 and pull request #5 came from an outside contributor on 2026-12-26, written with Claude Code and the repo's own rules. Reviewed here by reading the whole diff, without running the code on this PC: when the SSH config has no block of setup's for the server, setup runs ssh -G HOST before it asks and offers nothing when ssh already forwards the server's socket to the port, and with an ssh that knows tags also checks with ssh -P redit-local-ssh -G that redit-local ssh would skip it; doctor also checks each other server this computer keeps a key for when ssh forwards the socket there. The owner's review (posted with the owner's OK) asked for two changes: TestDoctorServerKeysNotListed failed on Windows, where a file in the keys folder's place counts as no folder, and doctor said a problem when ssh -G failed for a server known only by its key. The contributor fixed both in bfa5822 (a keys folder path holding NUL, which every system refuses; such a server is left out). CI passed on Linux, Windows and FreeBSD; GitHub's macOS job was cancelled twice for lack of Apple Silicon runners, so at the owner's choice the Claude session on the owner's Mac ran the full verify on bfa5822, end-to-end tests included, with the owner's OK there: it passed. Approved and squash-merged as f9f5adc with the owner's bypass; it closed issue #4. On main after the merge, the WSL suite passed, and verify passed once RD-114 fixed install tests that had come to depend on the owner's installed redit-local. The Windows keys folder case the contributor found is DRAFT-59. Docs came with the pull request: README, DESIGN, CHANGELOG.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Setup and doctor accept setup's SSH config lines wherever ssh finds them, such as a file the config includes or one block for several servers, from pull request #5 by an outside contributor, reviewed, fixed and merged as f9f5adc.
<!-- SECTION:FINAL_SUMMARY:END -->
