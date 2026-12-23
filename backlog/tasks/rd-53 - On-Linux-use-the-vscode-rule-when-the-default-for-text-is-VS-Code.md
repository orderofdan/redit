---
id: RD-53
title: On Linux, use the vscode rule when the default for text is VS Code
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T02:28:48Z'
updated_date: '2026-12-23T14:31:03Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-51's review: when xdg-mime's default for text/plain is VS Code's code.desktop, its Exec line starts Electron, which does not wait for the tab; on Windows a default that a rule starts is mapped to that rule, and the research recommends the same for Linux.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When xdg-mime names code.desktop or code_code.desktop for text/plain, the entry is an editor (not hidden, its TryExec found, not in a terminal) and VS Code's code command is installed, the system's editor is the built-in vscode rule, which waits for the file's tab.
- [x] #2 Otherwise, including VS Code's Flatpak and a code.desktop whose code command is missing, the entry's own Exec line is used, as before.
- [x] #3 redit-local run suggests redit-local editor only when it has an editor other than the system's own to offer.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-23. system_linux.go maps the desktop file IDs code.desktop (.deb, .rpm) and code_code.desktop (snap) to the vscode rule through ruleForDesktop, after the entry is read, so Hidden, TryExec and Terminal still count and only the Exec line is replaced; matching by program, as Windows's editorFor does, would never match, since the .deb's Exec program /usr/share/code/code is not the rule's /usr/share/code/bin/code. From the review: the check moved after the entry is read (a hidden code.desktop is no editor, with a test), the tests check the rule's name and wait, the snap's wording in the comment and the research, SETTINGS.md's Linux sentence, and redit-local run's line no longer suggests redit-local editor when it would offer only the editor in use (otherEditor, on every system). The review's last nice-to-have, a systemEditor test where code.desktop falls back to its Exec line without code installed, depends on the machine, since the rule's places are fixed paths; TestRuleForDesktop covers that part instead. Tests: TestSystemEditorOnLinux (VS Code, the snap, hidden), TestRuleForDesktop, TestOtherEditor, TestDefaultLine, in WSL; verify. Docs: DESIGN, SETTINGS, docs/research/local-editors.md Update, CHANGELOG. Manual check for the owner on a Linux desktop with VS Code: xdg-mime default code.desktop text/plain, then redit-local run names Visual Studio Code, and closing the tab applies the edit.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
On Linux, VS Code as the desktop's default for text starts through the built-in vscode rule, so closing the tab applies; redit-local run suggests redit-local editor only when there is another editor. Owner's check on a Linux desktop with VS Code is in the notes.
<!-- SECTION:FINAL_SUMMARY:END -->
