---
id: RD-74
title: Write only the file redit read
status: To Do
assignee: []
created_date: '2026-12-24T15:00:32Z'
updated_date: '2026-12-24T15:00:38Z'
labels: []
dependencies: []
ordinal: 111000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (an earlier finding). At apply, redit opens the file again by its name, following a link, and checks only that the content is what it sent. If the name now leads to another file with that content, such as one renamed over it or a link to a file elsewhere, redit writes there. Under sudo, in a folder others may write, that writes as root into a file the user never opened. The write should go ahead only while the name leads to the same file redit read, and treat anything else as a change made meanwhile, which asks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A file reached through a link is still written when the link leads to the same file as when redit read it, tested.
- [ ] #2 DESIGN.md, safety.md and SECURITY.md say that the check covers the file's identity as well as its content.
- [ ] #3 When the name leads to another file than the one redit read, even with the same content, redit writes nothing there and tells the user, keeping the edited copy, tested.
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
