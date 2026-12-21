---
id: RD-4.3.1.4
title: redit-local login on and off on Linux
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T10:36:07Z'
updated_date: '2026-12-21T21:04:22Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3.1
ordinal: 66000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
An XDG autostart entry, redit-local.desktop in the autostart folder of $XDG_CONFIG_HOME or ~/.config, runs redit-local run at login, hidden; for login = window it runs it in the first installed of a list of known terminals, since systemd's autostart generator, which GNOME and KDE use, ignores Terminal=true (decision 0013, owner 2026-12-21). login off deletes the entry. Research: docs/research/login-and-notifications.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local login on makes redit-local run start at login on Linux in the way login says, and redit-local login off removes it.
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
1. core: an XDG autostart entry (Type Application, Terminal false, NoDisplay) whose Exec quotes and escapes each argument as the Desktop Entry spec says, checked by reading it back with ParseDesktopEntry.
2. local, Linux: login on writes $XDG_CONFIG_HOME/autostart/redit-local.desktop running redit-local run; for login = window it runs it in the first installed of xdg-terminal-exec, x-terminal-emulator -e, gnome-terminal --, konsole -e, xfce4-terminal -x and mate-terminal -x (owner, 2026-12-21), since systemd's autostart generator, which GNOME and KDE use, ignores Terminal=true; none installed is a problem. login off deletes the file. No systemd user service: autostart runs in the session's environment, needs no systemctl, and the generator already sets Restart=no.
3. One test guard for macOS and Linux: login finds no home or config folder in tests unless a test asks for its temporary one.
4. Tests for the entry text and round trip everywhere; for Linux (WSL and CI) the files, the terminal choice with fake terminals on PATH, none installed, and failures.
5. Docs: DESIGN, SETTINGS, README, CHANGELOG, safety, tests rules, decision 0013, research Update.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. redit-local login on writes redit-local.desktop in the autostart folder of $XDG_CONFIG_HOME or ~/.config, with Exec running redit-local run, or for login = window running it in the first installed terminal of xdg-terminal-exec, x-terminal-emulator -e, gnome-terminal --, konsole -e, xfce4-terminal -x and mate-terminal -x, by full path; none installed is a problem naming them. login off deletes the entry. Deviation from the description, recorded in decision 0013: no systemd user service, and Terminal=false. Reading systemd's xdg-autostart-generator source showed that it ignores Terminal, so Terminal=true would give no terminal on GNOME and KDE; it also writes Restart=no and ties the unit to the graphical session, and an autostart entry runs with the session's DISPLAY, WAYLAND_DISPLAY and bus, which a user service gets only when the desktop imports them. The owner chose the known-terminals list (question, 2026-12-21). The entry starts nothing now, as on macOS. The test guard is now shared by macOS and Linux (loginRoot, guardLogin and loginInTemp in login_unix_test.go), removeIfThere and openWindow moved to login_unix.go, and LoginNotHere was removed since every system supports login now.

Tested: the entry text, and that ParseDesktopEntry reads back every argument of desktopExec, with spaces, quotes, dollar, backtick, backslash, percent, a literal %f, shell characters, a line break and a tab; on Linux (WSL here, Ubuntu in CI) the entry written for hidden and window with fake terminals on a PATH of their own, the terminal order and each one's arguments, none installed, an autostart folder in the way for on and off, and the guard. Linux tests name an editor in the settings, because a system without a desktop has no default editor and login on refuses settings run would refuse.

Manual checks for the owner on the Linux desktop LINDA runs on: run redit-local login on, log out and in, and check with redit-local log that the helper started once; set login = "window", run login on again, log out and in, and check which terminal opened, what LINDA says for it, whether it took the focus, and that Ctrl+C there stops the helper; then login off.

Docs updated: README step 4, DESIGN (the Linux part of the login bullet, the milestone line), SETTINGS (login on Linux), CHANGELOG (one entry for all three systems), .claude/rules/safety.md and tests.md, decision 0013, and the research doc's Update.

Code review: no blockers; both bugs and all should-fixes fixed. The generator runs only when the user's systemd starts or at daemon-reload, so on GNOME and KDE a change by login on or off is expected to take effect only then; this is now said in DESIGN, SETTINGS, decision 0013 and the research's untested list, and added to the owner's manual checks (log out and in quickly, and with an SSH session open). The rationale in DESIGN and decision 0013 now says that under the generator the entry is a user unit with the imported environment, as a service would be; the gains are one file, no systemctl and Restart=no. NoDisplay was dropped, since it would hide the entry from Startup Applications. TestFindTerminal pins each terminal's arguments with its own table. checkLoginFile in login_unix_test.go is shared by the macOS and Linux tests and also checks the file is alone in its folder; TestLoginGuard checks the shared guard on both. loginProblem in login_other.go builds the problem line once, and the unknown autostart folder is worded in output. The task description now matches decision 0013. Nice-to-haves done: the quote, dollar and backtick escapes are pinned, since the parser here accepts escapes real readers refuse; quoted arguments are escaped byte by byte; the terminal closing at a problem is said in SETTINGS and DESIGN; README reads as sentences. Not done: naming the chosen terminal in the Done line, which would make the window way a result of startAtLogin on one system only; and adding Ptyxis and GNOME Console to the list, which is the owner's list to change, and is offered to the owner in the reply.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local login on writes an XDG autostart entry, redit-local.desktop in ~/.config/autostart, that runs redit-local run at each login to the desktop, or for login = "window" runs it in the first installed of xdg-terminal-exec, x-terminal-emulator, gnome-terminal, konsole, xfce4-terminal and mate-terminal; redit-local login off deletes it. Terminal=true is not used, because systemd's generator on GNOME and KDE ignores it (decision 0013). Try on the Linux desktop: redit-local login on, log out and in, redit-local log. Still for the owner: every check on a real desktop listed in the notes, including whether a change takes effect after a quick log out and in.
<!-- SECTION:FINAL_SUMMARY:END -->
