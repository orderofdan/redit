---
id: RD-2.4.1
title: Settings for redit-local
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T16:58:59Z'
updated_date: '2026-12-19T17:10:56Z'
labels:
  - local
milestone: m-1
dependencies: []
parent_task_id: RD-2.4
ordinal: 25000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/local reads redit-local's settings: one TOML file in the standard config folder, parsed strictly so an unknown key is an error that names it, with a default for every key, all documented in docs/SETTINGS.md. M1 needs the port and the editor: a built-in rule by name (classic Notepad, Notepad++) or an exact command.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An unknown key, or a value of the wrong type, is an error that names the key and the file.
- [x] #2 A missing settings file gives every default: port 23348 and the system's text editor where a rule exists for it.
- [x] #3 Built-in rules exist for classic Notepad and Notepad++, with Notepad++ started as -multiInst -nosession -notabbar.
- [x] #4 docs/SETTINGS.md documents every key with its default.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Dependency github.com/BurntSushi/toml v1.6.0, decoding into a struct and refusing keys left undecoded (MetaData.Undecoded) and values of the wrong type, each named.
2. internal/local/settings.go: Settings{Port, Editor, EditorCommand}; LoadSettings(file) gives the defaults for a missing file; editor and editor_command together is an error; the port must be 1 to 65535.
3. The settings file is settings.toml in the config folder from os.UserConfigDir (APPDATA on Windows).
4. Built-in rules (local/rules.go): notepad (System32's notepad.exe, waits) and notepad++ (Program Files, -multiInst -nosession -notabbar, waits); the default on Windows is notepad, and elsewhere there is none until M3.
5. docs/SETTINGS.md and tests with pinned messages.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/local: settings.go (Settings with port, editor and editor_command; SettingsFile is settings.toml in os.UserConfigDir()/redit, %APPDATA%\redit on Windows; LoadSettings gives the defaults for a missing file, reads TOML strictly with github.com/BurntSushi/toml v1.6.0, refusing keys left undecoded by name, a wrong type or bad TOML with the parser's line and key, a port outside 1 to 65535, both editor keys, and an unknown rule; with neither editor key the default rule is used), rules.go (EditorRule, Rule), rules_windows.go (notepad: %SystemRoot%\System32\notepad.exe; notepad++: %ProgramFiles%\Notepad++\notepad++.exe -multiInst -nosession -notabbar; both wait; the default is notepad), rules_other.go (no rules or default until M3). output/local.go: SettingsProblem names the file, the problem and the keys, and points to docs/SETTINGS.md. New dependency: github.com/BurntSushi/toml v1.6.0, a strict TOML parser as DESIGN planned; its undecoded-key list and its errors both name the key (checked in a throwaway test before choosing it over go-toml/v2). Tested: defaults, a port, a command, a missing file; unknown keys, a wrong type, bad TOML, ports out of range, both editors, an unknown rule; the Windows rules and SystemRoot; on Windows and in WSL. Docs: docs/SETTINGS.md (new: file locations, every key and its default, the rules, examples), DESIGN (the M1 default), CLAUDE.md (the settings doc exists). Finding the system's own editor and rules for macOS and Linux stay in M3.

Review: no blockers, 2 bugs, 6 should-fix, 4 nice-to-have; all done. Bug one: BurntSushi/toml matches struct fields regardless of case and marks them decoded, so Port = 1 passed, and port with PORT gave a value that changed between runs. Settings are now decoded into map[string]any and each key is checked by its exact name and the Go type of its value (readPort, readEditor, readCommand), so case variants, tables, arrays of tables and inline tables are refused as unknown keys, reported by their top-level name; tested for each. Bug two: EditorRule.Waits is gone until M3, since wherever Store Notepad is installed the System32 path hands the file over and returns at once; SETTINGS.md and the rule's comment say so. Should-fix: SettingsError has a kind, key, found kind, value, line and cause, and every line is built in internal/output (SettingsUnreadable, SettingsNotTOML with its line, SettingsUnknownKeys, SettingsWrongType saying what the key must be, SettingsBadPort with the range and default, SettingsBothEditors, SettingsUnknownRule listing the rules, SettingsEmptyCommand, SettingsNoEditor), mapped by SettingsError.Problem; next steps point to the settings page's URL rather than a path in the repo; keys are listed with list(); Error() is a developer string with every field; an empty editor, an empty command and a command without a program are refused; with no editor and no default (macOS and Linux until M3), LoadSettings says so. Nice: one place for the defaults; the redit-local lines have their own test file and share checkLines with TestRedit; SETTINGS.md gives the port range, says setup comes later in M1, explains Store Notepad, Notepad++ elsewhere and single-quoted paths; SettingsFile has a test. Tests pass on Windows and in WSL.

Definition of Done item 2: verify --fast passes; the full verify's dead-code step waits for RD-2.4.4, as recorded on RD-2.3.4. Item 5 does not apply: settings write no file. Item 7: the changelog entry comes with RD-2.4.4, when redit-local can first be used.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local reads settings.toml from the config folder strictly: exact lower-case keys port, editor and editor_command, each value's kind checked, and every problem said in plain words with what is allowed. Built-in rules exist for Notepad and Notepad++; the default is Notepad on Windows. docs/SETTINGS.md describes it all.
<!-- SECTION:FINAL_SUMMARY:END -->
