---
id: RD-61
title: Keep a record for a file a session creates
status: To Do
assignee: []
created_date: '2026-12-24T00:22:47Z'
labels: []
dependencies: []
ordinal: 86000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 3.1), checked against the code. A file a session creates has no kept original and so no record (record.go skips files with no kept copy). A session cut off after creating one is seen only by its other files, which can be wrong: with redit new.conf a.conf killed after new.conf is written, the next run sees a.conf holding its original and removes its record without a word, leaving the session half applied; with redit a.conf new.conf cut while new.conf is written, the run says a.conf's write finished while new.conf is empty or partial, which a folder such as sudoers.d or conf.d loads. Write a record for a created file that says it did not exist, count it when deciding whether a session holds its edit, and let R remove the file again only while its name still leads to the file redit made.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A cut-off session that created a file is never settled without a word while the created file holds content, and the question names the created file, tested.
- [ ] #2 R for a created file removes it only while its name leads to the file redit made, and never writes through a link, tested.
- [ ] #3 DESIGN.md, decision 0004 and the safety rules describe the new record.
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
