---
id: RD-3.9
title: 'redit: name the real file when a caller passes a temporary copy'
status: To Do
assignee: []
created_date: '2026-12-20T21:25:39Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 54000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found in the RD-3.7 live check on the owner's server: sudoedit and systemctl edit pass temporary copies, so redit says 'Opened rd37-sudoedit0jp3LJJQ.txt' and 'Opened .#override.confb6fde99f0ab1fab9', which a screen reader reads as noise. DESIGN already promised 'Opened sshd_config (sudoedit of /etc/ssh/sshd_config)'. Work out the real file where it can be done reliably: systemctl's .#NAME plus 16 hexadecimal digits in the real folder, sudoedit's copy through the sudoedit process that started redit. Research first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 For sudoedit and systemctl edit, redit names the real file in its lines, as DESIGN describes, and falls back to the temporary name only when it cannot tell.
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
