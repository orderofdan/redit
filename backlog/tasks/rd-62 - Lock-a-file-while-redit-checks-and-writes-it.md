---
id: RD-62
title: Lock a file while redit checks and writes it
status: To Do
assignee: []
created_date: '2026-12-24T00:22:47Z'
labels: []
dependencies: []
ordinal: 87000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 4.2), checked against the code. Nothing locks the file redit writes: two redit sessions that both compare the content before either truncates both write, and the first one's edit is lost without a question. The window is from the comparison to the truncation, milliseconds on a local disk, longer on a slow one. In the same way, putting the original back after a failed write (putBack, and the undo in replace) writes over whatever the file holds without checking it still holds redit's new content. Take a non-blocking flock on each opened file from the comparison until the write ends, which creates no file and changes no inode, mode or time, so sudoedit and visudo are unaffected; say a file another redit is writing is busy; go on without a lock where the file system has none; and check the content before putting an original back.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A second redit applying to a file another redit holds locked writes nothing and says the file is busy, tested.
- [ ] #2 Putting an original back after a failed write leaves a file that no longer holds redit's new content alone and says so, tested.
- [ ] #3 A file system without locks still lets redit write, tested where it can be.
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
