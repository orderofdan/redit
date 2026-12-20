---
id: RD-10
title: >-
  Choose the editor without a settings file: in setup and with redit-local
  editor
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-20T01:47:24Z'
updated_date: '2026-12-20T01:48:05Z'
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
- [ ] #1 When no editor is chosen, setup lists the editors found on this computer, asks which to use, and writes the choice to settings.toml, keeping any other settings.
- [ ] #2 redit-local editor lists the editors found, says which is chosen now, asks, and writes the choice.
- [ ] #3 Each editor with a built-in rule is found where it is installed, and one that is not installed is not offered.
<!-- AC:END -->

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

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
RD-10.1 find installed editors: rules name their program; on Windows look in App Paths (HKCU, HKLM 64 and 32-bit views) then the usual folders; the same lookup when launching. RD-10.2 write the choice into settings.toml, keeping the port. RD-10.3 the question: in setup when no editor is chosen and more than one is found, and redit-local editor; output lines, docs.
<!-- SECTION:PLAN:END -->
