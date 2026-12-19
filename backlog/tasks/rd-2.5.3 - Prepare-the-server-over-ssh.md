---
id: RD-2.5.3
title: Prepare the server over ssh
status: To Do
assignee: []
created_date: '2026-12-19T18:51:21Z'
updated_date: '2026-12-19T19:03:33Z'
labels: []
dependencies: []
parent_task_id: RD-2.5
ordinal: 32000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Through the system's ssh: one connection reads the server's processor, user ID, home folder and whether /run/user/UID exists, and what redit already installed there (checksums of the key and the program); a second connection makes only the approved changes: the key in ~/.redit/keys/NAME.key (0600, folders 0700), ~/.redit (0700) when there is no /run/user/UID, and redit in ~/.local/bin/redit (0755), each written to a temporary name and renamed, then checked by checksum. ssh is behind an interface that tests replace.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The probe and the changes run through ssh with a fixed script; tests check the script against a fake ssh that runs it in a temporary home with sh.
- [ ] #2 The key is 0600 in a 0700 folder, ~/.redit is 0700, and a change whose checksum does not match is reported.
<!-- AC:END -->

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
From the RD-2.5.1 review: the probe reads uname -s and uname -m, trims them, and refuses a server that is not Linux before choosing a redit; an empty answer is a failed probe, not a processor.
<!-- SECTION:NOTES:END -->
