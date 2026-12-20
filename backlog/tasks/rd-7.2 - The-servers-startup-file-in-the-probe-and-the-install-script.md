---
id: RD-7.2
title: The server's startup file in the probe and the install script
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T23:55:49Z'
updated_date: '2026-12-20T00:01:33Z'
labels:
  - core
dependencies: []
parent_task_id: RD-7
ordinal: 38000
---

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The probe reports the login shell and, for each startup file setup may write, its checksum and content; the install script writes the chosen file in place only if it is unchanged since the probe, keeping its inode and mode, and creates it when missing.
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
Probe: shell from SHELL, and per startup file its checksum and base64 text up to 256 KiB, checked against each other. Install: Profile change written in place (unchanged check, decode to a private file in ~/.redit, check its sum, keep a private copy, cat over the file, restore or remove on failure through the EXIT trap). Tests run the real scripts in internal/local's Linux tests through fakeSSH.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The probe reports SHELL, which sshd sets from the user database, and for each of core.StartupFiles its checksum and, up to 256 KiB, its text in base64; ParseProbe refuses text that does not match its checksum. It now also needs wc and tr. The install script writes a StartupChange in place:
- it checks the file is unchanged since the probe;
- it decodes the new text into ~/.redit/startup.new and checks its checksum;
- it copies the old text to ~/.redit/startup.old;
- it writes with cat, so the inode, mode and any link are kept.
Its EXIT trap, now a cleanup function, puts the old text back, or removes a file that was not there, when the write fails. InstallOnServer checks the startup file's checksum in the final probe. Tests: TestParseProbe and TestParseProbeRefuses (startup cases) and TestInstallScriptStartup in core; with the real scripts through fakeSSH, TestInstallStartupThroughSSH (an existing .profile keeps its inode and mode, a missing .zshenv is made, fish's folders are made, nothing is left in ~/.redit) and TestInstallStartupFails (a cat that fails half way: the old text is back). The scripted probe answer in setup's tests has the new lines.
<!-- SECTION:NOTES:END -->
