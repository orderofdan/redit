---
id: RD-4.3.1.3
title: redit-local login on and off on macOS
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T10:36:06Z'
updated_date: '2026-12-21T20:00:21Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3.1
ordinal: 65000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A LaunchAgent in ~/Library/LaunchAgents runs redit-local run at login, hidden, or opens Terminal in the background running it for login = window; launchctl bootstrap and bootout load and remove it (docs/research/login-and-notifications.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local login on makes redit-local run start at login on macOS in the way login says, and redit-local login off removes it.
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
1. core: the LaunchAgent property list (RunAtLoad, Aqua, no KeepAlive, so neither a start problem nor redit-local stop restarts it), the .command script for Terminal, and ShellQuote moved down from output.
2. local, macOS: login on writes ~/Library/LaunchAgents/redit.redit-local.plist, running redit-local run, or for login = window running /usr/bin/open -g -j -a Terminal with redit-local.command beside the settings file; login off removes both. No launchctl call: launchd loads the folder at the next login, as Windows runs the Run key then, and a loaded agent whose file is gone does not run again.
3. The login setting is read by login on there, so the lines say to run login on again after changing it; the window way is worded per system.
4. Tests: core text tests everywhere; on macOS (CI), the files written, plutil -lint on the property list, and login off.
5. Docs: DESIGN, SETTINGS, README, CHANGELOG, safety rules, decision 0012, research Update; manual checks for the owner on a Mac.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. redit-local login on writes ~/Library/LaunchAgents/redit.redit-local.plist (RunAtLoad, LimitLoadToSessionType Aqua, ProcessType Interactive) running redit-local run, or for login = window running /usr/bin/open -g -j -a Terminal on redit-local.command beside the settings file, a 0700 script that execs redit-local run; login off deletes both. Two deliberate departures from the research, recorded in decision 0012: no KeepAlive, because a helper that stops with a problem (bad settings, port taken) would be restarted every ten seconds with a problem notification each time, and Windows restarts nothing either; and no launchctl, because bootstrap would start a second helper beside one already running, launchd loads the folder at the next login by itself, and a loaded agent whose file is gone runs no more since it runs only at load. Because the agent holds the login setting, the LoginOn line now says on every system to run login on again after setting login = window, and the window way is worded per system (LoginWindowWindows, LoginWindowMac, LoginWindowLinux); LoginNotChanged takes a per-system hint. ShellQuote moved from output to core, since the script needs it and output already imports core.

Tested: core.LaunchAgent text with XML escaping and a control character, core.RunCommand quoting, ShellQuote, all on every system. login_darwin_test.go, which runs only on GitHub's macOS runner, checks login off with nothing there, refused settings writing nothing, the hidden agent, the window agent with its script and mode 0700, plutil -lint on each agent, the script removed when switching back to hidden, and login off removing both. login on Linux says it does not work there yet, before reading settings. Linted and vetted for darwin, linux and windows here; WSL tests passed.

Manual checks for the owner on a Mac: run dist/redit-local-darwin-arm64 login on (built with go run ./internal/dev dist darwin/arm64), log out and in, and check with redit-local log that the helper started once, and whether macOS showed a Background Items Added notification; set login = "window", run login on again, log out and in, and check that Terminal stayed in the background, that Command+Tab reaches it, what VoiceOver says, whether Terminal asked before running the script, and that Ctrl+C there stops the helper; then login off. Also check that a start switched off in System Settings, General, Login Items stays off.

Docs updated: README step 4, DESIGN (the login bullet), SETTINGS (login on macOS and the PATH note for editor_command), CHANGELOG, .claude/rules/safety.md (the two files), decision 0012, and the research doc's Update.

Code review: the blocker, both bugs and all should-fixes fixed. A macOS test now makes ~/Library/LaunchAgents a plain file and pins the Problem lines of login on and off (TestLoginNotChangedMac). stopAtLogin no longer joins the two removal errors, which made the Problem line lose its root cause and could split it into two lines; it stops at the first. The SettingsBadWord words for login say "in a window", true on both systems. TestMain on macOS makes login find no home folder (agentsHome), and only tests that call agentsInHome after placesIn may write LaunchAgents, under the temporary HOME (TestLoginGuardMac checks the guard); the guard is guardLogin on each system. The test checks the property list's mode 0600 and that LaunchAgents holds only it. Without window, login on writes the agent before removing the script, so a failure never leaves an agent pointing at a missing script. LoginHintMac names the settings folder. LoginWindowLinux was dropped until RD-4.3.1.4. DESIGN's milestone line, tests.md, the PATH sentence in SETTINGS (hidden only; the window case is unverified), decision 0012's Login Items claim (unverified) and the research's manual checks were corrected. Nice-to-haves done: ShellQuote moved to core/shell.go; the two changelog entries merged; settings.go's login comments; loginHere's comment. Not drafted: a doctor check for a start switched off in Login Items, since no way to read that switch without administrator rights is known; it is already part of the doctor draft from RD-4.3.1.2 (DRAFT-20).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local login on writes a LaunchAgent, ~/Library/LaunchAgents/redit.redit-local.plist, that runs redit-local run once at each login to the Mac's desktop, or for login = "window" has Terminal run it in the background through redit-local.command beside the settings file; redit-local login off deletes both. There is no KeepAlive and no launchctl call (decision 0012), so nothing restarts the helper and no second one starts now. Try on a Mac: go run ./internal/dev dist darwin/arm64, then redit-local-darwin-arm64 login on, log out and in, and redit-local log. Still for the owner: every check on a real Mac listed in the notes, since only the files and plutil -lint are tested, on GitHub's macOS runner.
<!-- SECTION:FINAL_SUMMARY:END -->
