---
id: RD-36
title: doctor checks /usr/local/bin/redit against the redit it installs
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T04:29:29Z'
updated_date: '2026-12-22T10:27:56Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-28: when /usr/local/bin/redit exists on the server, redit-local doctor HOST could compare it with the redit it carries and say it is out of date or different, which catches a stale copy and a tampered one.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When the server has a /usr/local/bin/redit that differs from the redit this redit-local installs, setup and doctor HOST say so, with the command that updates it; doctor counts it as a problem, and nothing is said when there is none or it is the same.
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

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
core: the probe prints rootcopy=sum of /usr/local/bin/redit (core.RootCopy), Probe.RootCopySum, read leniently; planServer skips with output.RootCopyStale when it is a real sum and differs; pinned line; core parse test; local setup and doctor tests with a fake server answer.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the review of RD-31: redit-local setup could also notice, after it installs redit, a /usr/local/bin/redit that differs, and give the sudo install line then.

Built 2026-12-22. The probe also prints rootcopy, the checksum of /usr/local/bin/redit (core.RootCopy), read strictly as the other checksums are; setup's checkRootCopy, when it can read the copy, the copy differs from the redit it installs, redit there will be that one (as planStartup judges it), and setup was not stopped, gives RootCopyStale with the install command shared with RD-31's VersionOfCopy (updateCopy): doctor says it where it finds it, a Skipped line counted as a problem; setup says it after its last line, Done, Unchanged, Partly or Nothing agreed, so after setup is literally true. Review: its blocker fixed, setup's own path untested: TestSetupRootCopy covers the line after Unchanged, a declined install (no line), and a stop at an earlier question (no line); TestDoctorWithServer gains none, unreadable, the same and older. Its two bugs fixed: the line needed redit there to be this one, and not after a stop; the stop case passes even without that guard, since a stopped setup ends before its last line, so the guard is a safeguard. Should-fixes done: the strict read with rootcopy=none in probeAnswer, the end-to-end runSetup leaving out the line, which depends on the test machine, recorded in tests.md, the shared install command with the absolute path, the wording, skip's comment, ProbeScript's comment and DESIGN's list, the line placed after the end in setup. Nice-to-haves done: DESIGN says when it can read it; stopAtQuestion is a shared test helper now. A link or a copy the user owns is DRAFT-35. Docs: README, DESIGN, CHANGELOG, tests.md. Tests passed in WSL with the end-to-end tests, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
setup and doctor HOST say when the server's /usr/local/bin/redit differs from the redit they install, with the sudo install line that updates it; doctor counts it as a problem, and setup says it after its last line.
<!-- SECTION:FINAL_SUMMARY:END -->
