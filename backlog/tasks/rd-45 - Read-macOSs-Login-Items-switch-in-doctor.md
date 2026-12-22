---
id: RD-45
title: Read macOS's Login Items switch in doctor
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T02:20:47Z'
updated_date: '2026-12-22T22:44:15Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-19: macOS keeps the Login Items switch for a LaunchAgent in a background-items database, not in the plist, so redit-local doctor says redit-local run starts at login while it is switched off there. Research whether it can be read without administrator rights, and say it, or document the gap.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On macOS, doctor reads the Login Items switch for redit-local's LaunchAgent without administrator rights and, when it is off, says so and where to switch it on; when the switch cannot be read, doctor says what it says today.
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
core: LoginItemSwitchedOff(out) reads SMAppService's status (2 requiresApproval = off, 1 enabled = on, else unknown). local/login_darwin: loginItemStatus runs /usr/bin/osascript -l JavaScript with a fixed script calling statusForLegacyURL on the agent's path; loginNow gives loginSwitchedOff when it is off. output: LoginSwitchMac, and DoctorLoginSwitchedOff's next step for macOS, where login on cannot clear it. Tests: core table, darwin with the status replaced, and the real call on CI's macOS printing a status. Research doc Update; DESIGN, decision 0012 Update, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. Research first, recorded as an Update in docs/research/login-and-notifications.md: Apple documents SMAppService.statusForLegacyPlist(at:) for reading whether a property list's login item is switched off, without administrator rights, on macOS 13 and later; launchctl print-disabled does not show the switch, and sfltool dumpbtm needs administrator rights. Go on macOS has no cgo here, so doctor runs /usr/bin/osascript -l JavaScript with a fixed script (core.LoginItemScript) and the agent's path as its argument; only requiresApproval (2) is read as off (core.LoginItemOff), and anything else, or a failure, leaves doctor as before. The switched-off line on macOS says where to switch it on, since login on cannot. Review: no blockers or bugs. Should-fixes done: the loginState comment; one runOsascript for the notification and this, with the WaitDelay the new copy had dropped; tests.md and safety.md name the osascript call; each OS gives its own switched-off line (loginSwitchedOffLine), so the advice no longer hangs on comparing a display string. Nice-to-haves done: the line names the place once, in the order a user follows; DESIGN says except on macOS; the changelog names Linux's switch too; the owner's check notes the entry's and the pane's names. Not tested: the fallback when osascript fails, since its path is fixed and forcing a failure on CI would need a seam used by nothing else; the code is one expression. Docs: research, decision 0012 Update, DESIGN, CHANGELOG, tests.md, safety.md. Manual check for the owner on a Mac: redit-local login on, log out and in, switch redit-local off under System Settings, General, Login Items, run redit-local doctor and hear the switched-off line, switch it on and hear the OK line; note the entry's name there.

CI run 51162192515 passed on Linux, Windows and macOS: TestLoginItemScript ran there, so the osascript call through JavaScript for Automation works on GitHub's macOS runner and prints one of SMAppService's statuses. That it prints requiresApproval for an agent switched off is the owner's check on a Mac, listed above. The criterion is ticked on that basis.

Owner's check done 2026-12-22 on the owner's Mac (macOS 26.7.3, Apple Silicon) through a Claude Code session there, with the owner switching the item: the status was 3 before loading, 1 when loaded, 2 when switched off, 1 when switched on again, and doctor said the switched-off line and the OK line accordingly. The entry is listed as redit-local. Recorded in the research and in decision 0012's Update.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local doctor on macOS reads the Login Items switch for its LaunchAgent through osascript and SMAppService, without administrator rights, and says when it is off and where to switch it on. Owner's check on a Mac: switch it off in System Settings, General, Login Items, run redit-local doctor, then switch it on and run it again.
<!-- SECTION:FINAL_SUMMARY:END -->
