---
id: RD-49
title: A built-in VS Code rule on Windows that waits for the file's tab
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T20:39:18Z'
updated_date: '2026-12-23T01:20:41Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-46: code.cmd cannot be started, and Code.exe --wait alone does not wait when VS Code was not running. Start Code.exe with --waitMarkerFilePath and wait for the marker's deletion or the process's exit, or run cli.js with ELECTRON_RUN_AS_NODE found through bin\code.cmd (docs/research/local-editors.md, Update 2026-12-22). Needs a check on a PC with VS Code installed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On Windows, redit-local has a built-in vscode rule that starts VS Code's Code.exe without a batch file, running its cli.js with ELECTRON_RUN_AS_NODE=1, --wait and --new-window, so closing the file's tab applies; the cli.js path is read from VS Code's bin\code.cmd, which names the per-update folder.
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
core: VSCodeCLI(code.cmd text) gives the cli.js path relative to the install folder. local: EditorRule gains env and argsFor (arguments from the found program); Start uses them; Windows rule vscode with places in the per-user and machine install folders; vscodeCLI reads bin\code.cmd, falls back to resources\app\out\cli.js, refuses when missing. Tests: core table, the rule, vscodeCLI on a temporary install, Start passing env and arguments to the fake editor. Docs: SETTINGS, README, research, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. core.VSCodeCLI reads the cli.js path from VS Code's bin\code.cmd, refusing .. and %; EditorRule gains env and argsFor, which Start and doctor use; the Windows rule vscode finds Code.exe where Windows records it, in the per-user install folder or Program Files, and starts it on cli.js with ELECTRON_RUN_AS_NODE=1, VSCODE_DEV emptied, --wait and --new-window, so the process stays until the files' tabs close. A .txt association to Code.exe now gets this rule too. Review: its blocker fixed, the message for a missing cli.js built and pinned in output (EditorNoVSCodeCLI), saying to update or reinstall; its bug fixed, doctor reads the rule's arguments as Start would, so a VS Code without cli.js is a problem there (TestDoctorVSCodeWithoutCLI); should-fixes done: DESIGN's three places, SETTINGS on the system editor, the code advice and where Windows records it, the environment test with a value already there, the .txt association case; nice-to-haves done: the README's apply sentences, the line wording, Rule in the test, the research's note on ELECTRON_RUN_AS_NODE, marked unverified. Drafts made: --goto for a line, and a rule on macOS and Linux. Tests: core table, Start with the fake editor recording its arguments and environment, the rule, cli.js on temporary installs, doctor. Not testable here: VS Code is not installed and tests open no windows. Manual check for the owner on a Windows PC with VS Code: redit-local editor lists Visual Studio Code; choose it; with VS Code closed and with it running, redit FILE opens a new window; closing the tab applies; several_files = windows gives a window each; NVDA reads the Opened line. Docs: SETTINGS, README, DESIGN, research, CHANGELOG.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
On Windows, editor = "vscode" starts Visual Studio Code without a batch file, on its own cli.js with --wait --new-window, so closing the file's tab applies; doctor checks it can start. Owner's manual check with VS Code installed listed in the notes.
<!-- SECTION:FINAL_SUMMARY:END -->
