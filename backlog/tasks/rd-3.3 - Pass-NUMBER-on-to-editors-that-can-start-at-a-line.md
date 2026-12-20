---
id: RD-3.3
title: Pass +NUMBER on to editors that can start at a line
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T18:45:43Z'
updated_date: '2026-12-20T19:48:08Z'
labels:
  - local
dependencies: []
parent_task_id: RD-3
ordinal: 48000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit already sends the line to start on. The helper passes it to editors whose rule knows how, such as Notepad++ with -nNUMBER, and ignores it for the rest.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An editor rule with a line option gets the line from redit's +NUMBER; an editor without one is started as before.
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
1. Research note: Notepad++ -nLineNumber (manual), no line option known for Notepad, scope over several files undocumented.
2. EditorRule gains lineArg (Notepad++: -n) and AtLine, which adds lineArg+N after the rule's arguments; Start is unchanged and puts the arguments before the files.
3. The helper passes redit's line only for a session of one file, since the scope over several files is not documented and systemctl sends no line then.
4. Tests: AtLine, the Windows rules, editorFor with one and several files.
5. Docs: research Update, DESIGN, SETTINGS, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, built. Research: the Notepad++ manual's command-line page gives -n as '[-nLineNumber]', the number attached, options in any order, case sensitive, and does not say whether -n applies to every file or one (docs/research/local-editors.md, Update 2026-12-20). EditorRule gained lineArg (Notepad++: -n; Notepad: none) and AtLine(line), which adds lineArg plus the number after the rule's arguments, without changing the rule, when both are set. The helper's editorFor applies it only for a session of one file, since the scope over several is undocumented and systemctl sends no line for several. An editor_command gets no line. EditorRule grew past gocritic's copy limit, so the loops over rules index instead of copying. Tests: TestAtLine (line, none, a rule without the option, the rule unchanged), TestEditorForLine on Windows (Notepad++ with one file gets -n7, with two files only -multiInst -nosession), TestRulesOnWindows (lineArg of both rules). Docs: DESIGN, SETTINGS (the notepad++ rule, editor_command), the research Update, CHANGELOG. Manual check for the owner: on the server run 'redit +3 FILE' on a file of a few lines, with Notepad++ chosen, and hear Notepad++ open at line 3.

Review: no blockers or bugs. Fixed: the option is written -nNUMBER everywhere (DESIGN, SETTINGS, the rule's comment); TestEditorForLine compares the whole argument list; installedRules copies the rule before setting its program; the research Update marks Notepad's lack of a line option unverified; the plan matches what was built.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When a program asks redit to start at a line with +NUMBER, as systemctl edit and less do, and the session has one file, redit-local starts Notepad++ with -nNUMBER so it opens at that line. Classic Notepad has no such option and an editor_command gets no line; with several files no line is passed, since Notepad++'s manual does not say which file -n is for. To try: on the server run 'redit +3 FILE' on a file of a few lines with Notepad++ chosen, and hear Notepad++ open at line 3.
<!-- SECTION:FINAL_SUMMARY:END -->
