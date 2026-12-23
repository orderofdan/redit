---
id: RD-59
title: Name every crontab's copy crontab
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-23T20:36:22Z'
updated_date: '2026-12-23T21:19:46Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-58's review: cronie (RHEL, Fedora, AlmaLinux) makes its crontab -e copy with mkstemp as $TMPDIR/crontab.XXXXXX, six random characters, in /tmp when set-ID (docs/research/editor-callers.md). redit still names it crontab followed by six random characters, which a screen reader spells out. Check cronie's behaviour on a scratch machine first; its form cannot clash with Debian's, whose folder of that form holds a file named crontab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit names crontab -e's copy crontab on Debian, Ubuntu, cronie's systems, dcron's, systemd-cron's, BusyBox's, macOS and FreeBSD, and core's tests cover each form and near misses.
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

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Name the copies of cronie and dcron (/tmp/crontab.XXXXXX), systemd-cron (/tmp/crontab_XXXXXX) and BusyBox (the spool folder's name and .PID) crontab, alongside macOS's and FreeBSD's, by their form alone; test each in core; record the sources in editor-callers.md; docs and changelog.
<!-- SECTION:PLAN:END -->
