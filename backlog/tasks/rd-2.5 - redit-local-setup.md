---
id: RD-2.5
title: redit-local setup
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:16Z'
updated_date: '2026-12-19T18:51:49Z'
labels:
  - setup
milestone: m-1
dependencies:
  - RD-2.3
  - RD-2.4
parent_task_id: RD-2
ordinal: 14000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local setup HOST: create the key, copy it and the right redit binary to the server, and add a Host block with the RemoteForward line to the SSH config, asking before each change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Setup shows each change it will make to the SSH config and the server, and asks before making it.
- [ ] #2 The key is created with 32 random bytes and is readable only by the owner on both sides.
- [ ] #3 The RemoteForward path uses the server's /run/user/UID when it exists, and a 0700 folder under ~/.redit otherwise.
- [ ] #4 Running setup twice changes nothing the second time.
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
Owner, 2026-12-19: setup installs the redit built into redit-local now, and may download from GitHub releases later (decision 0009, DRAFT-15). Split into RD-2.5.1 (the build with redit inside), RD-2.5.2 (pure SSH config and naming in core), RD-2.5.3 (the server over ssh) and RD-2.5.4 (the setup command).
<!-- SECTION:NOTES:END -->
