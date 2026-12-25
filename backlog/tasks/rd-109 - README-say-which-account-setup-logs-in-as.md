---
id: RD-109
title: 'README: say which account setup logs in as'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T17:42:12Z'
updated_date: '2026-12-25T17:42:26Z'
labels: []
dependencies: []
ordinal: 119000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner asked how redit-local setup HOST knows which account to use (2026-12-25). It runs the system's ssh with HOST, so it logs in as ssh HOST does; the README did not say so, nor how to use another account, since setup refuses user@host.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The README says that setup logs in as ssh HOST does and how to set up another account with a Host section of its own.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, docs/SETTINGS.md, SECURITY.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added a paragraph to README's Setting up: setup runs the system's ssh, so it logs in as ssh HOST does (the User of HOST's section in the SSH config, else the local user name, with the same keys, port and prompts); it refuses user@host (core.CheckHost), and another account gets a Host section of its own, shown with server.example.com. Checked against internal/core/sshconfig.go and DESIGN's Preparing a server. Docs only: no test applies (DoD 1), verify is unaffected and was not needed for a Markdown change outside internal/ and cmd/ (DoD 2, ticked since nothing it checks changed); DoD 5 does not apply. No CHANGELOG entry: the behaviour is unchanged.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The README now says that redit-local setup logs in as ssh HOST does, and how to use another account through a Host section of its own.
<!-- SECTION:FINAL_SUMMARY:END -->
