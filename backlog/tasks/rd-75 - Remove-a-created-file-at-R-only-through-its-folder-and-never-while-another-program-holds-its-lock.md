---
id: RD-75
title: >-
  Remove a created file at R only through its folder, and never while another
  program holds its lock
status: To Do
assignee: []
created_date: '2026-12-24T00:53:31Z'
updated_date: '2026-12-24T15:00:48Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-61's review. uncreate (write.go) and removeIfSame (kept.go) check that a name still leads to the file redit made and then remove it by name. Under sudo, in a folder another user may write, a folder earlier in the path could be swapped for a link between the check and the removal, so root would unlink the same base name in another folder. Open the folder with os.OpenRoot and do the look, the read and the removal through it, so the unlink happens in the folder that was checked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 uncreate and removeIfSame look at, read and remove a created file through an os.Root of the folder they checked, tested with a folder swapped for a link between the steps.
- [ ] #2 R removes a file an unfinished write created only while no other program holds a lock on it, and otherwise says it was left, tested.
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
Widened on 2026-12-24 with the owner's go-ahead after the fifth outside review: removeIfSame, which R uses to remove a file an unfinished write created (kept.go), takes no lock, while uncreate leaves a file another program holds a lock on (RD-62). Both are the same removal, so they are done together.
<!-- SECTION:NOTES:END -->
