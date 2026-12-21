---
id: RD-4.2
title: The system's default text editor on each OS
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T01:43:12Z'
updated_date: '2026-12-21T03:52:42Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4
ordinal: 56000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From M3 the default is the system's own text editor: on Windows the program the shell names for .txt files (AssocQueryString), on macOS TextEdit through open, on Linux the desktop's default for text/plain. The first session says which editor was chosen and how to change it. TextEdit's first use warns once about smart quotes (DESIGN).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 With no editor chosen, redit-local uses the system's text editor where it can find one, and says which and how to change it.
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
1. Windows: AssocQueryString for .txt; a built-in rule when it is one; classic Notepad when none or OpenWith.exe. macOS: open -t. Linux: xdg-mime's .desktop for text/plain, parsed (core.ParseDesktopEntry), not one in a terminal.
2. defaultEditor becomes a function; settings, ChosenEditor and the editor choice use the system's editor.
3. redit-local run says which editor it uses when none is chosen, with the TextEdit note on macOS.
4. Tests; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, built. Windows: assocExecutable asks AssocQueryStringW (ASSOCSTR_EXECUTABLE, open) for .txt; on this PC it gives C:\WINDOWS\system32\NOTEPAD.EXE, which matches the notepad rule's place, so the rule is used with its options and wait; for an extension nothing opens it gives OpenWith.exe, the Pick an app dialog, which is never taken: classic Notepad stands in, as it does when the call fails. macOS: open -t, which returns at once. Linux: xdg-mime query default text/plain, the .desktop file found in XDG_DATA_HOME then XDG_DATA_DIRS under applications, parsed by core.ParseDesktopEntry (the [Desktop Entry] group, unlocalised Name, Exec split with quotes and escapes, field codes dropped with %f or %u meaning one file per start, %% kept), refused when Terminal=true. defaultEditor became a function giving the system editor's rule name; checkEditor, ChosenEditor and the editor choice use systemEditor. redit-local run says, when no editor is chosen, 'Default: redit-local opens files in Notepad, this computer's editor for text files, as none is chosen. Choose another with redit-local editor, or set editor_command in FILE.', with a note about TextEdit's smart quotes, dashes and text replacement on macOS. Tests: TestParseDesktopEntry, TestSystemEditorOnWindows (the .txt program; the Pick an app dialog never taken), TestSystemEditorOnLinux (a fake xdg-mime and data folder: a GUI editor, a terminal one, none), the new line's wording. Live on this PC with empty settings: the Default line named Notepad. Not tested: macOS (no Mac here; open -t is from its man page), a real Linux desktop's xdg-mime (the owner's LINDA desktop is a manual check). Docs: DESIGN, SETTINGS, README, CHANGELOG.

2026-12-20, after two reviews. The first review found that the tests depended on the machine (a .txt default of Notepad++ on Windows, macOS CI, the real xdg-mime on Linux) and that a session could start an empty command on Linux, as ChosenEditor asked the system again for every session. Now checkEditor finds the system's editor once, when the settings are read, and keeps it in Settings.system; ChosenEditor, the editor choice (Settings.systemName) and doctor use it, so they all agree, and xdg-mime runs once per reading of the settings. loadSettings and runEditor (through editorsHere) take the way to find it, which tests replace with notepadSystem or noSystemEditor (helpers_test.go); only TestSystemEditorOnLinux runs the lookup, against a stand-in xdg-mime. defaultEditor and hasSystemEditor are gone. Windows: editorFor turns the shell's answer into an editor and is table-tested (TestEditorFor): a built-in rule's program is that rule with its options and wait; notepad.exe and Microsoft's Store Notepad (WindowsApps\Microsoft.WindowsNotepad_) are the notepad rule; no answer and OpenWith.exe are classic Notepad; any other program, a Store app such as Notepads too, is used as it is. The call passes ASSOCF_NOTRUNCATE and ASSOCF_INIT_IGNOREUNKNOWN, and the test checks that an extension nothing opens now fails on this PC. The Default line has two wordings: where redit-local has built-in editors (Windows), 'Default: redit-local opens files in Notepad, as no editor is chosen. Choose another with redit-local editor, or set editor_command in FILE.'; elsewhere 'Set editor_command in FILE to use another.', with the TextEdit note on macOS, whose editor is named 'the default text editor'. defaultLine is tested with and without a chosen editor (TestDefaultLine). Linux: xdg-mime has a WaitDelay of one second; core.ParseDesktopEntry refuses Hidden=true and a Type other than Application and gives TryExec, which is checked on PATH; a desktop file ID with dashes is also looked up in subfolders (kde4-kate.desktop as kde4/kate.desktop). One finding did not apply: CLAUDE.md's status already said M2 was done. Docs updated: DESIGN (the default editor, the TextEdit note, the LINDA line, the M3 status), SETTINGS (editor), README (step 2), CHANGELOG, docs/research/local-editors.md (Update 2026-12-20, the system's default editor). Also this task: the PC's name was taken out of RD-3.6's notes, and the user folder and installed programs out of docs/research/login-and-notifications.md, which RD-4.3 will use. Manual checks for the owner: on the Mac, that redit-local run names the default text editor and open -t opens the file; on the LINDA desktop, which editor redit-local names and how it reads.

Definition of Done item 5 does not apply: this task changes only which editor the helper starts on this computer, and writes no server file.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Without a chosen editor, redit-local now uses the computer's own text editor: on Windows the program that opens .txt files (Notepad here, Notepad++ with its rule if it is the default, classic Notepad when Windows names none), on macOS open -t, and on Linux the desktop's default for plain text unless it runs in a terminal. It finds it once when it reads the settings, and redit-local run says which editor it uses and how to choose another. Try it: with no editor in settings.toml, start redit-local run and listen for the Default line. Still to check by the owner: macOS and a real Linux desktop with LINDA.
<!-- SECTION:FINAL_SUMMARY:END -->
