---
id: RD-7.2
title: The server's startup file in the probe and the install script
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T23:55:49Z'
updated_date: '2026-12-20T00:42:32Z'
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
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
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

Correction to the note above, after RD-7's reviews: the install no longer stages through ~/.redit/startup.new and startup.old. It makes a private folder of its own for each run with mktemp -d in ~/.redit. It decodes and checks the new text there, copies the old text there and checks that copy against the probe's checksum, sets a copied flag, and writes over the file with cat and syncs it. The cleanup restores only from this run's copy. When that fails too, it keeps the copy, names its path on standard error, and exits 5. The probe needs mktemp too, reports an unwritable startup file, and treats a file that changed while it read it as unreadable. The real-script tests run in dash and in bash --posix (TestInstallStartupInEachShell), and in busybox sh where it is installed, which WSL is not. They cover a linked .bash_profile, a failed write put back, a new file removed, and a failed restore kept. TestInstallStartupChanged and TestProbeStartupFiles (just under, exactly at and over 256 KiB, and an unwritable file) are new.

Definition of Done item 7: the CHANGELOG entry for this work is written once, under RD-7.3, where people using redit first notice it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Part of RD-7: see RD-7's summary. Reviewed twice with RD-7 as a whole; every finding is fixed or recorded in RD-7's notes.
<!-- SECTION:FINAL_SUMMARY:END -->
