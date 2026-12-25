---
id: DRAFT-59
title: Remove a created file with funlinkat on FreeBSD
status: Draft
assignee: []
created_date: '2026-12-25T04:52:47Z'
updated_date: '2026-12-25T09:27:40Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-104. FreeBSD 13 and later have funlinkat(2), system call 568, which removes a name only while it refers to the same file as an open descriptor, and fails with EDEADLK otherwise, so the check and the removal of a file redit created could be one step there (docs/research/file-calls-on-open-files.md). golang.org/x/sys v0.51.0 has no Funlinkat wrapper and no SYS_FUNLINKAT number for FreeBSD, so it would be a raw system call by number. Its folder descriptor comes from os.Root's Open("."), as RD-106's unlinkat already takes it, and uncreate would keep the file open until the removal. Keep the two steps on Linux and macOS.
<!-- SECTION:DESCRIPTION:END -->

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
