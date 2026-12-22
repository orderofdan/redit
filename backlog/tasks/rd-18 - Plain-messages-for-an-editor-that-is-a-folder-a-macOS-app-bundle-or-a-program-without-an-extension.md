---
id: RD-18
title: >-
  Plain messages for an editor that is a folder, a macOS app bundle, or a
  program without an extension
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T17:40:23Z'
updated_date: '2026-12-22T02:03:44Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-2.4.3 review: a folder given as editor_command gives permission denied on Unix, a macOS /Applications/X.app gives permission denied, and a Windows program without an extension gives not found. Each should say what is wrong in plain words. Also, for the owner by hand: whether an App Execution Alias in WindowsApps, such as the Store's notepad.exe, starts as editor_command.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each of the three cases has its own pinned line that says what to give instead.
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
1. In Locate, when the program is not found or not allowed and its path, as given with a folder, names something that is there: a folder ending in .app is a macOS app, other folders are folders, and on Windows a plain file is a program without .exe or .com; each gets its own reason on the LaunchError.
2. Lines: EditorIsFolder and EditorIsApp in output, and the existing EditorNotProgram for the file without an extension.
3. Tests: each case with real folders and files in t.TempDir, and the lines pinned.
4. Manual check for the owner: an App Execution Alias in WindowsApps as editor_command (it would open a window, so tests do not try it).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. Locate asks notAProgram, when LookPath fails for a program given with a folder, what is there: a folder ending in .app is a macOS app (EditorIsApp, suggesting ["open", "-a", PATH], which opens the files in it), another folder is a folder (EditorIsFolder), and, when LookPath said not found, a plain file is one Windows does not start (the existing EditorNotProgram). Review: no blockers; its bug is fixed: the suggested line wrote the path as a TOML literal string, which cannot hold a single quote, so it is now quoted as SaveEditor writes strings, pinned with a path holding a quote; should-fixes done: the unverified advice to use the program in Contents/MacOS was dropped, SETTINGS no longer repeats the Windows rule and says open returns at once, so editor_waits stays false, and the Windows case has a test of its own (TestLocateNoExtension). Not taken: limiting the .app line to macOS, harmless elsewhere. Drafted: a plain line for a non-executable file on Unix, and naming an open -a editor after its app. Manual check for the owner, which tests do not do since it would open a window: whether an App Execution Alias in %LOCALAPPDATA%\Microsoft\WindowsApps, such as the Store's notepad.exe, starts as editor_command. Tests: TestLocateFolder (folder and .app, every system), TestLocateNoExtension (Windows), output pins; verify and WSL passed. Docs: SETTINGS (editor_command), CHANGELOG.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
An editor_command that names a folder, a macOS app, or on Windows a file without .exe now gets a plain line saying what it is and what to give instead (for an app, ["open", "-a", APP]).
<!-- SECTION:FINAL_SUMMARY:END -->
