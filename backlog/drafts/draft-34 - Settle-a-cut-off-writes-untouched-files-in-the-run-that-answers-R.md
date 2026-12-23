---
id: DRAFT-34
title: Settle a cut-off write's untouched files in the run that answers R
status: Draft
assignee: []
created_date: '2026-12-23T22:27:47Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found in the live RD-39 check on 2026-12-23: redit was killed while writing five files, leaving f1 written, f2 cut and f3 to f5 holding their originals. The next run asked about f1 and f2, and R put both back, but the kept copies and records of f3 to f5, about 25 MB, stayed until a third run settled them without a word. Once R or D has settled every other file of a batch, the same run could settle the files that still hold their original.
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
