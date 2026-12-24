---
id: RD-94
title: Pin the numbers the docs quote to their constants
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T11:32:37Z'
updated_date: '2026-12-24T20:24:16Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-69 review. SECURITY.md and DESIGN.md quote 20 files, 20 sessions, 20 a minute, 8 places, 100 dropped folders, 8 MiB, 40 MiB, 14 days, 10 and 30 seconds and 5 seconds of lock wait. A test that reads the docs and checks each number against its constant would keep them from going stale.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tests check that the limits SECURITY.md and DESIGN.md quote in digits are the constants the code has.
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
TestDocLimits (internal/local) checks the phrases SECURITY.md and DESIGN.md quote in digits against proto.MaxFiles, MaxFileSize, MaxTotalSize, maxSessions, maxPerMinute, maxOpening, handshakeTimeout, openTimeout, maxDropped and sessionAge, failing for a size that is not a whole number of MiB; TestDocTimes (internal/remote) checks the lock wait, dialTimeout and redit's handshake wait, and that redit waits a minute for the editor to open, which DESIGN.md says in words. testutil.RepoDoc reads a document from the repo's root with whitespace collapsed, for both packages. Numbers the docs say in words, such as eight places, are not checked. Review: the phrases first left out, the shared reader and the MiB check were added. Docs: none changed; this pins them. verify passed on Windows; the tests passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Tests now fail when a limit in the code changes and SECURITY.md or DESIGN.md still quotes the old number.
<!-- SECTION:FINAL_SUMMARY:END -->
