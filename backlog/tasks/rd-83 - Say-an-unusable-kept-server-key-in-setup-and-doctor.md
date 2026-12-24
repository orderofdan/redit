---
id: RD-83
title: Say an unusable kept server key in setup and doctor
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T08:17:33Z'
updated_date: '2026-12-24T18:16:20Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-67's review. findServerKey skips a kept key file it cannot use, such as one others can read, so setup makes a new key and the old file stays, while the helper's line says to delete it. setup and doctor HOST should say such a file for the host, or setup should remove it once the server holds its new key.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 setup and doctor HOST say a key kept for the host that other users can read, naming the file to delete, and give the host a new key, tested.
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
readServerKey now names the host of a file others can read, still with no key (pinned in TestReadServerKey, since the nil key is the safety property); findServerKey returns the files for the host that others can read; setup's serverKeyText says KeptKeyUnusable for each, worded by whether another usable key is kept ('gets a new key instead' or 'uses its other kept key'), with s.say rather than s.skip, so doctor HOST, which runs setup as a check, does not count it as a change setup cannot make. Files whose text is broken name no host and are left out; the helper's own line names them. TestSetupKeptKeyUnusable (in setup_test.go, with shareWithOthers, so it runs on Windows through an access list and on Unix through the mode) covers setup and the check, a host with both a shared and a usable key, and another host left alone. Docs: DESIGN.md (setup's key), CHANGELOG. Review: the wording when another key is kept, the check-mode count, the test's place and the key contract were fixed. verify --fast passed on Windows; the local tests passed in WSL.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
setup and doctor HOST say when the key kept for a server cannot be used because other users can read it, naming the file to delete.
<!-- SECTION:FINAL_SUMMARY:END -->
