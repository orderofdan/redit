---
id: RD-4.5.2
title: setup writes its SSH config lines so a tagged ssh skips them
status: To Do
assignee: []
created_date: '2026-12-21T22:36:55Z'
labels: []
dependencies: []
parent_task_id: RD-4.5
ordinal: 70000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With ssh 9.4 or later, setup writes its block as Match originalhost HOST !tagged redit-local-ssh, so ssh -P redit-local-ssh makes no fixed forward and plain ssh is unchanged (owner, 2026-12-21). With an older ssh, read from ssh -V, it keeps today's Host lines. doctor accepts both forms.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 setup writes the Match form when ssh -V says 9.4 or later and the Host form otherwise, ssh -G HOST still shows the forward, ssh -G -P redit-local-ssh HOST shows none, and a second run replaces a block of the other form.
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
