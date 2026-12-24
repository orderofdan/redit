---
id: RD-60
title: Restore an interrupted write made through a link
status: To Do
assignee: []
created_date: '2026-12-24T00:22:46Z'
labels: []
dependencies: []
ordinal: 85000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 3.4), checked against the code. An ordinary edit follows a link (prepare in write.go), but the kept original's record stores filepath.Abs of the name typed, the link itself, with the dev and inode of the file it leads to (record.go). The next run's lookAtFile does an Lstat of that name, sees a link, and says the file was changed or replaced since, offering only D and Enter, so an interrupted edit of, for example, /etc/nginx/sites-enabled/default can only be put back by hand. Record the file the link leads to, keep the typed name for display without making it look like a caller's copy, and keep refusing a name that became a link later.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A write made through a link and cut off is offered R on the next run and R puts the original back into the file the link leads to, tested.
- [ ] #2 A record whose file was replaced by a link, or whose link was pointed elsewhere, after the write still offers only D and Enter, tested.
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
