---
id: RD-2.4.2
title: Private session folders
status: To Do
assignee: []
created_date: '2026-12-19T16:59:00Z'
labels:
  - local
milestone: m-1
dependencies: []
parent_task_id: RD-2.4
ordinal: 26000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Each session gets a new folder under the sessions folder, readable only by the owner (mode 0700 on Unix, an access list on Windows), and each file of a session its own subfolder holding the file under its safe name (core.SafeName), so two files never share a path. A finished session's folder is deleted; a cancelled or failed one is kept and its path reported; folders older than 14 days are removed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Session folders are readable only by the owner, on Windows through an access list.
- [ ] #2 Two files of one session never share a path, even with the same name or names that differ only in case.
- [ ] #3 A saved or unchanged session deletes its folder; a cancelled or failed one keeps it and reports its path; old ones are removed after 14 days.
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
