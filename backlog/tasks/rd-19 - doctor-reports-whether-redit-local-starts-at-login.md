---
id: RD-19
title: doctor reports whether redit-local starts at login
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T19:09:45Z'
updated_date: '2026-12-22T02:20:48Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local doctor says whether login is on, whether the Run value names the redit-local.exe that runs doctor, and whether Task Manager switched the start off, with the command that fixes each (from the review of RD-4.3.1.2).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local doctor says whether redit-local run starts at login, and says as a problem, with the command that fixes it, a start set up by another copy of redit-local or before the login setting changed, and on Windows one switched off in Task Manager.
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
1. Per system, loginNow(program, window): off, current, stale, or (Windows) switched off, by comparing what is there with what login on would write now: the Run value and the StartupApproved value; the LaunchAgent and its script; the autostart entry.
2. doctor runs it with this program and the settings' login, through a field tests replace, and says an OK line or a problem with redit-local login on.
3. Tests: each system's loginNow against what login on wrote, changed, removed, and on Windows switched off; doctor's lines through a fake; output pins.
4. Docs: DESIGN's doctor bullet, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. loginNow per system compares what is there with what login on would set up now: Windows the Run value (without regard to letter case) and Task Manager's switch (odd first byte = off); macOS the LaunchAgent and, for window, its script; Linux the autostart entry read with ParseDesktopEntry, which must run this program's run, directly without window and through any terminal redit-local knows, with its own arguments, with window, and is switched off with Hidden=true. doctor asks it with the login setting through a Login field, set by newDoctor only where login works (not on a Windows before 11 24H2, where login on refuses), and says DoctorLogin, DoctorLoginStale, DoctorLoginSwitchedOff (with where the system keeps the switch) or DoctorLoginUnreadable. Review: its blocker is fixed: the check was never reached through a whole doctor run in tests; TestDoctorAllOK now expects the login line between the helper and the forwards, a stale start counts as a problem in DoctorDone, and with settings that cannot be read the check is not made. Its bug too (old Windows). Should-fixes done: Linux no longer calls an entry stale for another terminal of the list, or a different path to it, and reads Hidden=true as switched off; Windows compares paths without letter case; the switch helper in the tests takes the byte; the Doctor comment; the manual check in the research doc and here. Nice-to-haves: a shorter stale line true on every system, the unreadable line names the file and says to check it, only a missing switch counts as never touched, the macOS gap said in DESIGN and drafted, one loginNowIs helper for macOS and Linux tests. Checked: dist\redit-local.exe doctor on this PC says login is off. Manual check for the owner: switch redit-local off in Task Manager's Startup apps after redit-local login on, run redit-local doctor and hear the switched-off line, then switch it on and hear OK. Docs: DESIGN (doctor), SETTINGS (login), CHANGELOG, research doc Update. One run of go test on the local and output packages together failed once with its output cut off; five later runs passed, so it is noted, not explained.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local doctor says whether redit-local run starts at login, and as a problem when what starts it is out of date (a moved copy, or a changed login setting) or switched off (Task Manager, or the Linux desktop), with redit-local login on as the fix.
<!-- SECTION:FINAL_SUMMARY:END -->
