---
id: DRAFT-34
title: A built-in VS Code rule on Windows that waits for the file's tab
status: Draft
assignee: []
created_date: '2026-12-22T20:39:18Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-46: code.cmd cannot be started, and Code.exe --wait alone does not wait when VS Code was not running. Start Code.exe with --waitMarkerFilePath and wait for the marker's deletion or the process's exit, or run cli.js with ELECTRON_RUN_AS_NODE found through bin\code.cmd (docs/research/local-editors.md, Update 2026-12-22). Needs a check on a PC with VS Code installed.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->
