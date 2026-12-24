---
id: RD-65
title: Smaller fixes from the outside review of 2026-12-23
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T00:22:54Z'
updated_date: '2026-12-24T05:46:26Z'
labels: []
dependencies: []
ordinal: 90000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The findings of the outside review of 2026-12-23 that were checked against the code and found real but minor, each a small fix. The larger ones are RD-60 to RD-64; DRAFT-34 covers the review's 3.8.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every subtask is done or explained.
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

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The eight smaller fixes from the outside review of 2026-12-23 are done: one run at a time looks at kept originals (RD-65.1), the cut-off question says another program may have changed the file (RD-65.2), the first read of a file is bounded (RD-65.3), setup's staging names cannot be redirected and the key never goes into an open ~/.redit (RD-65.4), the SSH config is put back only while it holds setup's write (RD-65.5), the helper keeps listening after running out of file handles and a port change cannot strand it (RD-65.6), old session folders go while the helper runs and doctor counts them (RD-65.7), and the sshd timer removes only its own drop-in (RD-65.8). Follow-ups are drafts 35 to 41.
<!-- SECTION:FINAL_SUMMARY:END -->
