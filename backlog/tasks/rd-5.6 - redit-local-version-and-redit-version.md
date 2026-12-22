---
id: RD-5.6
title: redit-local version and redit --version
status: To Do
assignee: []
created_date: '2026-12-22T20:48:17Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 78000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner, 2026-12-22: a version command would be useful. redit-local version and redit --version say the release version from the tag, such as 0.1.0, and the commit, or that it is a build from an untagged checkout; doctor names redit-local's version. redit is run as an editor, so only the exact first argument --version is the option, and ./--version still opens a file of that name.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit-local version and redit --version print the version and commit read from the program's build information, pinned in tests, and a development build says so.
- [ ] #2 doctor names the version of redit-local it runs.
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
