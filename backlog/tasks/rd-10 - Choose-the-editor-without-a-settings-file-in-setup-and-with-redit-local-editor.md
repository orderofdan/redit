---
id: RD-10
title: >-
  Choose the editor without a settings file: in setup and with redit-local
  editor
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T01:47:24Z'
updated_date: '2026-12-20T02:14:13Z'
labels:
  - core
milestone: m-1
dependencies: []
ordinal: 40000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner found making settings.toml by hand too fiddly (2026-12-19) and chose both: when no editor is chosen, redit-local setup HOST lists the editors it finds on this computer and asks which to use, by number, and writes settings.toml itself; redit-local editor does the same at any time to change it. Detection finds where each editor with a built-in rule is actually installed (on Windows from the registry and the usual folders), so a Notepad++ outside C:\Program Files works too. Only editors with a built-in rule are offered.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When no editor is chosen, setup lists the editors found on this computer, asks which to use, and writes the choice to settings.toml, keeping any other settings.
- [x] #2 redit-local editor lists the editors found, says which is chosen now, asks, and writes the choice.
- [x] #3 Each editor with a built-in rule is found where it is installed, and one that is not installed is not offered.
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
RD-10.1 find installed editors: rules name their program; on Windows look in App Paths (HKCU, HKLM 64 and 32-bit views) then the usual folders; the same lookup when launching. RD-10.2 write the choice into settings.toml, keeping the port. RD-10.3 the question: in setup when no editor is chosen and more than one is found, and redit-local editor; output lines, docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Review of RD-10 (2026-12-19): one blocker, three bugs and nine should-fix items, all fixed:
- installedRules() is tested with fakes, including an editor that is not installed.
- A failed write of the settings says output.EditorNotSaved through saveProblem, not NoPlace.
- SetupStoppedAtQuestion says nothing was changed on the host or in the SSH config, since an editor chosen first stays saved; DESIGN says the same.
- redit-local editor with no rules and an editor_command set says EditorOwnOnly and exits 0.
- NoEditorsFound and SettingsNoEditor share setCommand, with the settings link.
- SettingsUnknownRule and the editor-not-started lines name redit-local editor.
- The list marks the default ('used now by default') and names a chosen editor that is not installed (output.EditorNow).
- The stale LoadSettings comment, DESIGN's command list, the CHANGELOG wording and the README status line are fixed.
- Tests were added for the stop, the end of input and an own command only (runEditor with the editors given), SaveEditor with editor = 5 and an empty command, TestMainUsage with editor x, and the registry's %VARIABLES% expansion (ProgramFilesPath).
Taken from the nice-to-haves:
- the notepad rule is taken only from System32;
- App Paths values that are not full paths are ignored;
- SaveEditor writes through a linked settings file (TestSaveEditorThroughLink, skipped where links cannot be made);
- settingsKeys is shared;
- loadForChoice serves redit-local editor, SaveEditor and setup;
- a stop says EditorCancelled;
- the header mentions setup.
Left open, for the owner: in setup, any answer but a number leaves nothing chosen, so setup asks again for the next server. Not taken: the say and problem closures in runEditor, which are three lines.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local editor lists the editors redit-local knows that are installed on this computer, by number, says which is used now (chosen, by default, your own command, or a choice no longer installed), and saves the one you type, rewriting settings.toml with the port kept. setup HOST asks the same first when nothing is chosen and more than one editor is found. Notepad++ is found through Windows' App Paths and its usual folders, so a 32-bit or per-user install works too. To try it: go run ./internal/dev dist, then dist\redit-local.exe editor, type 2 for Notepad++ and press Enter. Still for the owner: how NVDA reads the Choose line and the question.
<!-- SECTION:FINAL_SUMMARY:END -->
