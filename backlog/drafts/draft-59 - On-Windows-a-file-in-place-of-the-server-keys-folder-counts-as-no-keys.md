---
id: DRAFT-59
title: On Windows, a file in place of the server keys folder counts as no keys
status: Draft
assignee: []
created_date: '2026-12-26T17:33:11Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by the contributor of pull request #5 (2026-12-26): on Windows, when a file sits where the folder of server keys (servers/ beside this computer's key) should be, listing it reports the folder as missing, so redit-local servers, doctor and the helper treat it as holding no keys rather than saying there is a problem. On Linux and macOS the same case is a listing error. Only something that put a file there causes it, so it is minor; the fix would say a problem when the path exists but is not a folder, on every system.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, docs/SETTINGS.md, SECURITY.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->
