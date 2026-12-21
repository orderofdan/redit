---
id: RD-4.3.3
title: Problems as native notifications on each OS
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T03:26:06Z'
updated_date: '2026-12-21T07:11:56Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3
ordinal: 62000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The helper's problems come as the system's own notifications, which screen readers announce: Windows toast notifications, macOS notifications, and the freedesktop notification service on Linux (owner, 2026-12-20). Research first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each problem the helper says also comes as a native notification on Windows, macOS and Linux, unless the settings turn it off.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Setting notifications: problems (default), all or none (owner, 2026-12-21: two settings, login and notifications); a shared reader for settings that take one of a few words; SaveEditor keeps it.
2. Helper: Notify, set by Run to the system's notifier; problems notify unless none, other lines with all; Run's own lines go through the helper; a failing notifier is said once.
3. Per OS: Windows toasts through WinRT (combase, no new dependency) with the app ID registered under HKCU AppUserModelId; macOS osascript display notification with the text as arguments; Linux org.freedesktop.Notifications through godbus, critical for problems.
4. Tests never show a notification: TestMain replaces the notifier; a Windows test runs every step but Show; a Linux test answers Notify on a private dbus-daemon; the toast XML and the osascript arguments are pure and tested in core.
5. Docs: SETTINGS, DESIGN, README, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-21, built. Owner, 2026-12-21: two settings, login (RD-4.3.1) and notifications, rather than one with three ways. The setting notifications takes problems (the default), all or none, read by readWord, which several_files now shares (SettingsBadSeveralFiles became SettingsBadWord with the key); SaveEditor keeps it. Helper.Notify(text, problem) is called by problemLine unless none, and by say with all; Run sets it to notifyHere, which is systemNotify, and its own lines (start problems, the log's problem, Ready, Default, old folders not removed) now go through the helper, so they notify too; a failing notifier is said once (NotifyFailed), in the window and the log, never as a notification. Windows (notify_windows.go): a toast through the Windows Runtime with combase.dll's RoInitialize, RoActivateInstance, RoGetActivationFactory and WindowsCreateString, and COM method calls by their place in the table (no cgo, no new dependency), on a locked thread; the app ID redit.redit-local is registered under HKCU Software\Classes\AppUserModelId with DisplayName redit-local at the first notification. macOS: osascript with core.OsascriptArgs, the text an argument to the run handler. Linux: org.freedesktop.Notifications.Notify through github.com/godbus/dbus/v5 v5.2.4, the new dependency (BSD-2-Clause, needing only golang.org/x/sys, which redit has; writing the D-Bus wire protocol by hand is not worth it, and notify-send is not always installed), urgency critical for problems, normal otherwise. core.ToastXML escapes the text. Tests: TestToastXML, TestOsascriptArgs, TestHelperNotifies (each setting, unread settings, a failure said once), TestRun (the start problem notified, Ready not), TestToastWithoutShowing (every Windows step but Show, for an unregistered ID; broken XML refused), TestNotifyOnBus (WSL: a private dbus-daemon and a fake service get the call with its arguments and urgency), settings cases, TestNotifyLines. TestMain replaces the notifier so no test shows one. Manual checks for the owner: a real toast on Windows and what NVDA says (start redit-local run with no key, or with the port taken); macOS: a notification through osascript and VoiceOver; Linux: the desktop's notification and LINDA. Docs: SETTINGS (notifications, the files the editor choice keeps), DESIGN, README step 4, CHANGELOG, .claude/rules/tests.md, docs/research/login-and-notifications.md (Update 2026-12-21, notifications as built).

2026-12-21, after the first review, this replaces the notes above where they differ. comCall carries //go:uintptrescapes, as x/sys's LazyProc.Call does, so the out-parameters it passes as numbers stay alive and in place during the call. The gosec exclusion for G103 and G115 is in .golangci.yml for notify_windows.go only, not a file-wide nolint. Linux connects with SessionBusPrivateNoAutoStartup, Auth and Hello, so it never starts a dbus-launch of its own; each call has a 10-second timeout; GetCapabilities is asked first, and a service that lists body-markup gets the text escaped (core.EscapeMarkup). Notifications go through a queue of 16 shown by one goroutine (startNotifications, stopNotifications), so a session's reply to redit never waits on one; a full queue drops the line from the notifications only; Run waits up to 15 seconds at its end for those still queued, so the problem that stopped it is shown. macOS runs /usr/bin/osascript by its full path, and osascript's own words become the error's cause. NotifyFailed takes the system's hint, output.NotifyHintWindows, NotifyHintMac and NotifyHintLinux, each pinned in a full line. SettingsBadSeveralFiles and SettingsBadNotifications became output.SettingsBadWord, with each key's words. Tests added: TestEscapeMarkup, TestNotifyNeverWaits (a notifier that never answers; 48 problems said at once; the end waits only so long), TestNotifyOnBus with a service that reads markup (markup an atomic, which the race detector asked for); TestRun restores the notifier it replaced, and TestMain uses noNotify. Docs: .claude/rules/safety.md (osascript and the registry value as the helper's exceptions), DESIGN (godbus in the dependencies, the log and notifications in internal/local's summary, the queue, markup and no bus of its own), SETTINGS (where macOS may list the notifications, unverified).

2026-12-21, after the second review. The words of each setting that takes one live in wordSettings, which readWord reads, and TestEveryWordSaid checks that output.SettingsBadWord says every word of each. TestNotifyNeverWaits runs in a synctest bubble and checks that saying a problem takes no time, that the end waits exactly its limit for a notifier that does not answer, and that the line being shown plus the queue's 16 are shown and the rest dropped. TestNotifyOnBus also calls systemNotify itself through DBUS_SESSION_BUS_ADDRESS set to the private bus, so the connection without autostart, Auth and Hello is tested. NotifyHintWindows no longer points at the notification switch in Settings, since turning redit-local's notifications off there probably makes Show succeed silently rather than fail (unverified); it names what can fail: Windows' notifications and the user's registry. Manual check for the owner, added to the ones above: whether a toast is silent or fails with redit-local's notifications turned off. The acceptance criterion is ticked on the strength of the automated tests of each OS's path up to the system call (Windows up to Show, Linux on a real bus, macOS the arguments); showing a real notification on each OS is the owner's manual check, as no test may show one. Definition of Done item 5 does not apply: notifications write no server file.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Problems that redit-local run says now also come as the computer's own notifications: Windows toasts under the name redit-local, macOS notifications through osascript, and the Linux desktop's notifications, marked critical. The setting notifications chooses problems (the default), all (every line, for a helper that runs hidden) or none. Notifications never hold up a session, and a failure to show them is said once in the window and the log. Try it: start dist\redit-local.exe run while another redit-local run holds the port, and listen for the notification. Still to check by the owner: what NVDA, VoiceOver and LINDA say for one, and macOS and Linux generally.
<!-- SECTION:FINAL_SUMMARY:END -->
