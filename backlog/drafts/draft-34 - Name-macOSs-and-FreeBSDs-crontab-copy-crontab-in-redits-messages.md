---
id: DRAFT-34
title: Name macOS's and FreeBSD's crontab copy crontab in redit's messages
status: Draft
assignee: []
created_date: '2026-12-23T19:24:09Z'
updated_date: '2026-12-23T19:38:23Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-57: Debian's crontab -e edits /tmp/crontab.XXXXXX/crontab, so redit says crontab, but macOS's and FreeBSD's crontab edit /tmp/crontab.XXXXXXXXXX, so redit's Opened and Cancelled lines say crontab followed by ten random characters, which a screen reader spells out. core.CopiesOf could name that copy crontab when crontab -e started redit, as it names sudoedit's and systemctl edit's copies.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit names macOS's and FreeBSD's crontab copy crontab, and the end-to-end test pins the full output.Opened and output.Cancelled lines for crontab again.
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
