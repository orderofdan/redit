---
id: RD-24
title: Define the server's layout once, for setup and redit
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T19:35:25Z'
updated_date: '2026-12-22T03:31:25Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-2.5.3 review: core/server.go names ~/.redit, ~/.redit/keys, NAME.key and /run/user/UID for setup, and internal/remote/places.go and connect.go name the same places for redit on the server. Move the names into core and build remote's Places from them, so setup and redit cannot drift apart.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit on the server and setup take ~/.redit, its keys folder, the key's name and the runtime folder from the same functions in core.
- [x] #2 The server's folders, the key file's name and the runtime folder are defined once in core, and both setup's scripts and redit's places use them.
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
Export ServerReditDir, ServerKeysDir, ServerCopiesDir, RunUserDir and KeyFileName in core/server.go; use them in core's scripts and in remote's places and connect; tests unchanged must pass, plus a test that redit's places for a home are the ones setup writes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. core/server.go defines the server's layout once: ServerReditDir, and ServerKeysDir and ServerCopiesDir built from it, KeyFileName, ServerKey from it, and RunUserDir from runUserBase, which the probe script also uses for its runtime-folder test. redit's placesFor and connect build the socket folders, the keys folder, the copies folder and the key's path from them, so setup and redit cannot drift apart; behaviour is unchanged, under sudo too (the copies stay in root's own home). TestPlacesMatchSetup checks that redit reads the key where setup writes it and looks for the socket in setup's folder, with and without /run/user. Test plumbing (keyFor, the e2e cleanup and key) now uses the same functions; the literal paths in TestPlacesFor, core's InstallScript expectations and local's server tests stay literal on purpose, so an accidental change to a layout that installed servers depend on fails a test. Review: no blockers or bugs; both should-fixes done (the probe's /run/user through runUserBase, an accurate comment on the constants), and the nice-to-haves (the constants built from ServerReditDir, no FromSlash, the test plumbing, the test's name). The pinned ~/.redit wording in output stays as prose. Docs: none affected, since nothing users see changed. Tests passed here, in WSL with the end-to-end tests, and verify passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The server's folders, the key's file name and the runtime folder are defined once in core and used by setup's scripts and by redit; nothing users see changed.
<!-- SECTION:FINAL_SUMMARY:END -->
