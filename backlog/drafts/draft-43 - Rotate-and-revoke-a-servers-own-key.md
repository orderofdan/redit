---
id: DRAFT-43
title: Rotate and revoke a server's own key
status: Draft
assignee: []
created_date: '2026-12-24T08:17:32Z'
updated_date: '2026-12-24T15:00:57Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-67's review. setup always reuses the key this computer keeps for a host, and older kept keys for the same host stay valid in the helper, so replacing or removing one server's key means deleting files in servers/ by hand. Add a way: setup replaces the kept key when asked, removing the old file once the server holds the new one, and a command removes one server's key.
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
From the fifth outside review (3.4): two setup runs for the same host at once can both find no kept key and each make one, and both files stay. Serializing setup per host, or keeping only the key the server holds once setup ends, belongs with this draft.
<!-- SECTION:NOTES:END -->
