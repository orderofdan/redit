---
id: RD-76
title: Say what redit cannot promise in SECURITY.md's opening
status: To Do
assignee: []
created_date: '2026-12-24T15:00:49Z'
labels: []
dependencies: []
ordinal: 112000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (3.6). SECURITY.md's first section says every error leaves the file untouched and a session of several files is written all or none, and only the next section says a crash or a failed put-back can leave a file cut off. The opening should qualify those promises where they are made. It should also say that deleting a server's key in servers/ stops new sessions from that server at once but does not end one already open, which ends when its editor or connection does, or with redit-local stop.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 SECURITY.md's guarantees name their limits where they are made, pointing at the section that explains them.
- [ ] #2 SECURITY.md says that deleting a server's key refuses its new sessions at once and that a session already open lasts until it ends or redit-local stop ends it, checked against helper.go.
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
