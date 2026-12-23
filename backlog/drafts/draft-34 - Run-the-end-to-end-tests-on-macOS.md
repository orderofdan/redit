---
id: DRAFT-34
title: Run the end-to-end tests on macOS
status: Draft
assignee: []
created_date: '2026-12-23T17:17:04Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-52.3: the end-to-end tests (internal/local/e2e_linux_test.go) run an unprivileged sshd on Linux only. On macOS they would need Apple's sshd to run as an ordinary user with its own config, a socket folder short enough for macOS's 103-byte limit, and the callers checked for macOS: git, visudo -f on a scratch file, and crontab -e, whose behaviour after a cancelled editor must be confirmed to install nothing before the test may run it there.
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
