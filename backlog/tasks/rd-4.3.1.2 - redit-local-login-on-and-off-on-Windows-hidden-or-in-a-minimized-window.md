---
id: RD-4.3.1.2
title: redit-local login on and off on Windows, hidden or in a minimized window
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T10:36:06Z'
updated_date: '2026-12-21T19:09:51Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3.1
ordinal: 64000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The setting login takes hidden (the default, owner 2026-12-21) or window. redit-local login on writes the Run value under HKCU so redit-local run starts at login, and login off removes it. Started at login with login = window, the helper opens its own console minimized without taking focus (AllocConsoleWithOptions); hidden, it opens none.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local login on makes redit-local run start at login on Windows, hidden or in a minimized window as login says, and redit-local login off removes it.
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
1. Add the login setting (hidden, the default, or window) to Settings, wordSettings, SaveEditor and SETTINGS.md.
2. Add redit-local login on and login off: on Windows they write and delete the value redit-local under HKCU\Software\Microsoft\Windows\CurrentVersion\Run, holding the quoted path of redit-local.exe and run, within 260 characters; elsewhere they say the command is not ready on this system yet (RD-4.3.1.3 and RD-4.3.1.4).
3. In redit-local run on Windows, when it has no console, as at login, and login is window, open a console with AllocConsoleWithOptions, minimized without focus (SW_SHOWMINNOACTIVE), titled redit-local, and say the lines there as well as in the log; when that fails, say a problem and run hidden.
4. Tests: the Run value against a private registry hive in t.TempDir (RegLoadAppKey), so tests never touch the real Run key; the settings; the output lines; which way run chooses. No test opens a window.
5. Check by hand on this PC: login on and off against the real Run key, and a hidden start with login = window, to hear whether Windows Terminal takes the window over.
6. Docs: README, DESIGN, SETTINGS, CHANGELOG, usage text.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Manual check for the owner, from RD-4.3.1.1: after redit-local login on, sign out and in again; no window appears; dist\redit-local.exe log says Ready with the time of the login; edit a file from a server, and Notepad++ comes to the front, or its taskbar button flashes, which is then a problem to fix.

Built 2026-12-21. redit-local login on writes the value redit-local under HKCU\Software\Microsoft\Windows\CurrentVersion\Run with the quoted path of redit-local.exe and run, after reading the settings (it refuses settings run would refuse) and checking the 260-character limit; login off deletes that value and says whether there was one. The new setting login is hidden (default) or window. redit-local run that finds no console and has login = window opens one with AllocConsoleWithOptions, minimized without focus, titled redit-local, and says its lines there and in the log; there is no separate login argument, so a start from Win+R with login = window also opens the window (decision 0011). On macOS and Linux login on and off say that they do not work there yet.

Surprise: Go's runtime Ctrl+C handler is never called for a console allocated after the program started without one; Windows then ends the program with STATUS_CONTROL_C_EXIT, skipping its ending (stop file, notifications). A handler registered with SetConsoleCtrlHandler after the allocation is called, so the window registers its own, which stops run for Ctrl+C and Ctrl+Break and, waiting up to 10 seconds, for closing, logoff and shutdown. Recorded in the research doc's Update.

Tested automatically: the login setting (read, refused, kept by SaveEditor); every new line pinned; Main's usage for login; login on and off against a private registry hive loaded with RegLoadAppKeyW from t.TempDir(), including replacing an earlier value, the 260-character limit at the boundary, refused settings, and an unusable key root; shownIn's choice of window for each case; Run with login = window and a fake window, which says the terminal Ready line there and stops when the window's stop is called; the handler for each console event; the ALLOC_CONSOLE_OPTIONS layout; login on other systems in WSL. TestMain replaces the window with one that fails, so no test opens a window. Checked that the real Run key had no redit-local value after the tests.

Checked by hand on this PC with dist\redit-local.exe: login on and off against the real Run key, and the value removed again; a start with Start-Process and login = window in scratch folders opened a classic console window (not Windows Terminal), minimized, without taking the foreground, titled redit-local, holding the Ready and Default lines; Ctrl+C sent into it and WM_CLOSE to it both stopped the helper with status 0 and removed the stop file.

Manual checks for the owner: run dist\redit-local login on, sign out and in again; no window appears; dist\redit-local log says Ready with the time of the login; edit a file from a server, and Notepad++ comes to the front, or its taskbar button flashes, which is then a problem to fix. Then set login = "window" in the settings file, sign out and in, and check with Alt+Tab that NVDA says redit-local for the minimized window, that it holds the Ready line, and that Ctrl+C there stops the helper. Run dist\redit-local login off at the end if you do not want it.

Docs updated: README step 4, DESIGN (command list, the login bullet replacing the placeholder, internal/local list, M3 status), SETTINGS (login key, the keys SaveEditor keeps), CHANGELOG, .claude/rules/safety.md (the Run value), .claude/rules/tests.md (the window fake and the private hive), the research doc's Update, and the new decision 0011. .golangci.yml lets login_windows.go and its test pass pointers to Windows as notify_windows.go does.

Code review: no blockers; all four bugs and six should-fixes fixed. login on reads the settings with LoadSettings, as run does, and refuses an unknown editor or an empty editor_command too (tested). login on and off delete the value Task Manager keeps under Explorer\StartupApproved\Run when the start is switched off there, so login on starts it again (tested against the private hive with Task Manager's disabled value 3; that Windows honours this at a real login is a manual check). login on and off refuse on Windows before 11 24H2, told by the missing AllocConsoleWithOptions, because there Windows ignores the manifest and would open an ordinary focused console at login (LoginOldWindows, tested with a missing function). On macOS and Linux, login says it does not work there before reading any settings, so TestLoginNotHere reads nothing and stays parallel. openWindow frees the console when anything after allocating it fails, and treats a result other than a new console as no window. TestMain points the Run key's root at no key, and privateRunKey restores that, so no test can write the real Run key. The LoginOn line names the settings file; LoginTooLong says at login. DESIGN, CHANGELOG, README, decision 0011, safety.md and the research Update were corrected (hidden versus window, before 24H2, StartupApproved, the 260 limit as documented and untested). Nice-to-haves done: one sayDone and sayProblem pair shared by RunLogin, Main and stopper; the closeWait comment; a Run test for a window that cannot be opened; settingsFileIn in helpers_test.go, used by every test that needed the settings file; a clearer length boundary in the test. Skipped on purpose: LocalUsage names redit-local login on every system, because RD-4.3.1.3 and RD-4.3.1.4 add it there next and login itself says it does not work there yet. Drafted: doctor reports whether login is on and whether the Run value names this redit-local.exe.

Added manual check for the owner: switch redit-local off in Task Manager, Startup apps, run dist\redit-local login on, sign out and in, and check that the helper started (dist\redit-local log).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local login on sets redit-local run to start at each Windows login through the value redit-local in the user's Run key, and redit-local login off removes it; both clear a start that Task Manager switched off. The new setting login chooses hidden (the default) or window, where the helper opens its own console minimized, without taking the focus, titled redit-local, with its own Ctrl+C and close handler because Go's does not hear a console opened later. login refuses settings run would refuse, commands over 260 characters, and Windows before 11 24H2; macOS and Linux say it does not work there yet. Try: dist\redit-local login on, sign out and in, then dist\redit-local log. Still for the owner: a real login, hidden and with login = "window" (Alt+Tab, NVDA, Ctrl+C), Notepad++ coming to the front from a login-started helper, and a start switched off in Task Manager coming back after login on.
<!-- SECTION:FINAL_SUMMARY:END -->
