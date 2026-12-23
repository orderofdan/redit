---
id: RD-55
title: Run the FreeBSD CI tests as a user without root
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T14:47:38Z'
updated_date: '2026-12-23T17:52:23Z'
labels: []
dependencies: []
ordinal: 84000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-54's review: vmactions/freebsd-vm runs the job as root, so the permission tests skip on FreeBSD.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The FreeBSD job in verify.yml runs the tests of redit's packages as an unprivileged user in its virtual machine, so the tests that need a permission refused, such as TestEditNoPermission, run there instead of skipping.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-23: the FreeBSD job's prepare adds the user tester with pw useradd, and run makes the checkout readable and runs the tests through su tester -c 'sh -es' after checking the user is not root. CI run 51398590489 passed on FreeBSD as tester, with remote, core, proto, output and idle ok; the permission tests skip only when the uid is 0, so they ran. Review: no bugs; the workflow test now pins the whole run block, so the tests can only run inside tester's shell; the research's line about the job running as root got a dated Update in docs/research/macos-freebsd-servers.md; docs/research/github-actions.md cites FreeBSD's su(1) on why -c comes after the user's name, and the workflow says so. cmd/redit has no tests, which predates this task; a draft records it. Docs: CLAUDE.md's CI line, both research documents. No CHANGELOG line: CI only.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The FreeBSD CI job runs redit's tests as an ordinary user, so the permission tests run there; they passed on the first run.
<!-- SECTION:FINAL_SUMMARY:END -->
