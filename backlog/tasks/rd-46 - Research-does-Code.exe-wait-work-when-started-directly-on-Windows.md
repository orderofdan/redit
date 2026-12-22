---
id: RD-46
title: 'Research: does Code.exe --wait work when started directly on Windows'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T17:40:23Z'
updated_date: '2026-12-22T20:39:24Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-2.4.3 review: redit-local refuses batch files on Windows, and VS Code's code command is bin\code.cmd, so a built-in VS Code rule must start Code.exe. Find out whether Code.exe with --wait and --new-window waits for the file's tab as the code command does, and record it in docs/research/local-editors.md before M3 adds the rule.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/local-editors.md says, with sources and dates, how to start VS Code on Windows so that it waits, without a batch file.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Researched 2026-12-22 from VS Code's source on GitHub, recorded as an Update in docs/research/local-editors.md, and the sentence that called it unverified now points there. Code.exe --wait alone waits only when VS Code is already running; otherwise it becomes VS Code and does not exit when the tab closes. Two ways avoid the batch file: Code.exe with ELECTRON_RUN_AS_NODE=1 and cli.js, whose folder now changes with each update, or Code.exe with a marker file through the hidden --waitMarkerFilePath, waiting for the marker's deletion or the process's exit. The rule itself is new work, drafted as DRAFT-34. No code changed, so the code-reviewer agent was not run, and verify, the screen-reader item, the file-safety item and the changelog do not apply; docs changed: the research only.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
docs/research/local-editors.md records how to start VS Code on Windows so that it waits for the file's tab without code.cmd; the rule itself is DRAFT-34.
<!-- SECTION:FINAL_SUMMARY:END -->
