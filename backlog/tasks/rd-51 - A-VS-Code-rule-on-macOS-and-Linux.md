---
id: RD-51
title: A VS Code rule on macOS and Linux
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T01:18:24Z'
updated_date: '2026-12-23T02:32:48Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-49's review: code --wait --new-window on macOS and Linux, when those systems get built-in rules.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On macOS and Linux, redit-local has a built-in vscode rule that starts VS Code's code command with --wait and --new-window, found on PATH or where VS Code installs it, so closing the file's tab applies, and opens at redit's line with --goto when the copy's path has no colon.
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
rules: rules_darwin.go and rules_linux.go with the vscode rule and its places; listedPrograms on macOS and Linux finds exe on PATH; groups passes no line for a path with a colon after its volume. Tests: the rule on each system, listedPrograms, the colon. Docs: SETTINGS (macOS and Linux now have a rule), README, DESIGN, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. One constructor, vscodeRule, gives VS Code's rule on every system (--wait, --new-window, --goto, waiting for the tabs); Windows adds Code.exe's cli.js and environment. On macOS and Linux it runs the code command, found on PATH (listedPrograms now looks there outside Windows) or in its install places: the app in /Applications or ~/Applications on macOS, /usr/bin, /snap/bin and /usr/share/code/bin on Linux. A copy whose path holds a colon after its volume gets no line (colonAfterVolume). Review: its blocker fixed, the places pinned on each system (TestVSCodePlacesMac, TestVSCodePlacesLinux), and these notes; its bug fixed, redit-local run now suggests redit-local editor only when an editor it knows is installed; should-fixes done: the stale comments, one constructor, the editor list naming the system's default when it is not one of the listed editors, the no-editor line suggesting redit-local editor when there is one to choose, DESIGN and SETTINGS on choosing and going back to the default, the research Update; nice-to-haves done: login PATH on macOS in SETTINGS, the editor_waits example, named cases; a draft for using the rule when Linux's default for text is VS Code. Not done: a test with no editor installed, which needs a seam InstalledEditors does not have. Tests: the rule on each system, PATH lookup, colons, the Choose and no-editor lines, verify, WSL; the macOS places test runs on CI's macOS. Manual check for the owner on a Mac with VS Code: editor = "vscode", closing the tab applies, redit +12 FILE opens at line 12, two files open at once. Docs: README, DESIGN, SETTINGS, research, CHANGELOG.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
VS Code is a built-in editor on macOS and Linux too, through its code command, waiting for the tabs and opening at the line; the editor list names the system's default when it is not listed.
<!-- SECTION:FINAL_SUMMARY:END -->
