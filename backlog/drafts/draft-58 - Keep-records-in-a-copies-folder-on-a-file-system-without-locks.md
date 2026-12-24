---
id: DRAFT-58
title: Keep records in a copies folder on a file system without locks
status: Draft
assignee: []
created_date: '2026-12-24T16:58:38Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-77's review. A record of a write is made with a waiting flock, and a run that looks at kept originals takes a record it can lock as a write that never finished. On a file system without locks, such as an NFS home without its lock daemon, making the record fails, so redit writes nothing there at all. Making it without a lock would let a second run, started during a write, take that write's record as unfinished and forget it or offer R over the applied edit. A way that tells a write in progress from an unfinished one without a lock, such as skipping records whose write began less than a minute ago, would let such a home write, with the limit stated in DESIGN.md, safety.md and SECURITY.md.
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
