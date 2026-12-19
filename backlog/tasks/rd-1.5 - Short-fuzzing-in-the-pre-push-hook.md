---
id: RD-1.5
title: Short fuzzing in the pre-push hook
status: To Do
assignee: []
created_date: '2026-12-19T14:20:41Z'
updated_date: '2026-12-19T14:29:45Z'
labels:
  - tooling
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 18000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RD-1.3 left short fuzzing to the pre-push hook until fuzz targets existed (docs/research/go-toolchain.md, step 9). internal/proto now has FuzzDecode and FuzzHelperHandshake. The hook should run each fuzz target briefly on the pushed commit, so a crash the seeds miss is found before CI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pre-push runs go test -run '^$' -fuzz for each fuzz target in the repo for 10 seconds, found by listing them rather than by a fixed list.
- [ ] #2 A fuzz failure refuses the push and names the target and the failing input's file.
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
