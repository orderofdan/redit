---
id: RD-2.4.3
title: Launch the editor
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T16:59:01Z'
updated_date: '2026-12-19T17:51:06Z'
labels:
  - local
milestone: m-1
dependencies: []
parent_task_id: RD-2.4
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/local starts the configured editor with its exact command and the file's real path, never by file type, and says which editor opened the file. Tests use the test binary as a fake editor; no test opens a window.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The editor is launched with its exact configured command and the file's real path, never by file type.
- [x] #2 An editor that cannot be started gives an error that names it and what to change in the settings.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Settings.ChosenEditor gives the editor to start: the user's editor_command, named after its program, or the built-in rule.
2. EditorRule.Start runs the exact program with its arguments and each file's real path, through exec.Command, without waiting for the window; it returns the process's Wait for the caller to collect it.
3. LaunchError and output.EditorNotStarted name the editor, its program and the settings file to change.
4. Tests use the test binary as the editor through TestMain, which records its arguments; a missing program gives the LaunchError.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/local/launch.go: Settings.ChosenEditor gives an EditorRule, from editor_command (named after its program's base name without extension) or the built-in rule; it needs settings from LoadSettings. EditorRule.Start finds the program with exec.LookPath first, as Windows would, refusing a bare name found only in the current folder (ErrDot); then refuses, through startsDirectly, any program Windows would not start itself; then runs that exact path with exec.Command, its arguments, then each file's real path, in a session (Setsid, launch_unix.go) or process group (CREATE_NEW_PROCESS_GROUP, launch_windows.go) of its own. It returns cmd.Wait for the caller to collect the process: the helper in RD-2.4.4 calls it in the background, and M3's wait mode will wait on it. No context: stopping the helper must never kill an editor that may hold unsaved text (noctx directive with that reason).

Why startsDirectly: Go quotes Windows arguments for CommandLineToArgvW only, not for cmd.exe (the doc of os/exec Command in go1.27.5), so a .bat or .cmd editor would let a server's file name such as a&calc.txt run commands on this computer. exec.Command replaces Path only for a bare name, so the check runs on what LookPath found, and it allows only .exe and .com after dropping trailing dots and spaces, which Windows drops too (the bypass of Rust's BatBadBut fix). Recorded in docs/research/local-editors.md, Update 2026-12-19.

Messages, in internal/output: EditorNotFound (the program is not where the settings say, or not on PATH), EditorNotStarted (found but failed, with the cause stripped of Go's quoted path through exec.Error and reason()), EditorNotProgram (names the program as found, such as code.cmd for code, and says to give the .exe). LaunchError.Problem chooses among them.

Tests: the test binary is the fake editor through TestMain; it records its arguments, which must equal the rule's arguments then the files, including a path with a space and non-ASCII letters, and its process group, which on Unix must differ from the test's. A missing full path and a missing bare name give EditorNotFound naming them; a found program that fails gives EditorNotStarted with the cause alone. On Windows a .cmd, a .BAT, a bare name on PATH, a full and a relative path without the extension, and a trailing dot are all refused with errNotProgram, naming the batch file found; startsDirectly has a table of cases. ChosenEditor for a command and for each rule (none outside Windows until M3). All lines pinned in output. Tests pass on Windows and in WSL. Not tested: the Windows process group flag, which matters for console editors only.

Docs: SETTINGS (how editor_command runs, .exe and .com only on Windows), DESIGN (Choosing and launching your editor), research local-editors.md (Update 2026-12-19). Manual check for the owner, with RD-2.7: Notepad and Notepad++ open a session file from the helper.

Review: 1 blocker, 2 bugs, 5 should-fix, 4 nice-to-have; all fixed as above. Follow-ups: draft-11 (whether Code.exe --wait works when started directly) and draft-12 (plain messages for a folder, a macOS app bundle and a Windows program without an extension; a manual check of an App Execution Alias).

Second review: 0 blockers, 2 bugs, 5 should-fix, 5 nice-to-have; all fixed. Bugs: a found program that fails to start (such as a script whose interpreter is missing, which fails with ENOENT) was reported as missing; now LaunchError.NotFound is set only when exec.LookPath fails, and every Start failure gives EditorNotStarted (tested on Unix with a #!/nonexistent/interpreter script). EditorNotStarted drops the trailing full stop of a Windows reason and fills in its %1 with the program (pinned with Windows's wording for ERROR_BAD_EXE_FORMAT). Should-fix: a bare name found only in the current folder (exec.ErrDot) is not found, and a bare name gets EditorNotOnPath, which says to install it or give its full path (tested with t.Chdir and PATH set to .); EditorNotProgram is two sentences and holds for .lnk, .ps1 and .vbs as well as batch files; SETTINGS says the editor must open its own window, that a bare name is looked up on PATH only, and that a relative path depends on the folder redit-local started in; the research note now says the process group on Windows covers only Ctrl+C for console editors; TestStart passes a file named a&b %PATH% ^x $HOME !y.txt and checks it arrives unchanged, on Windows and Linux. Nice: otherEditor holds the shared end of the editor lines; the fake editor records its session id, which on Unix must parse and differ from the test's (Setsid, not only a new group); the name given to exec.Command has trailing dots and spaces dropped on Windows (startPath), so Go never looks it up again; programName drops only .exe and .com, on Windows only (org.gnome.TextEditor stays whole), tested per system; launch_other.go uses !windows like rules_other.go. Tests pass on Windows and in WSL; verify --fast passes.

Definition of Done: item 2, verify --fast passes, and the full verify's dead-code step waits for RD-2.4.4, as recorded on RD-2.3.4. Item 5 does not apply: nothing here writes a server file or a session copy. Item 7: nothing users see until RD-2.4.4, which adds the changelog entry.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local starts the configured editor with its exact program and arguments, then each file's real path, without a shell and without waiting, in a session or process group of its own so Ctrl+C in its terminal cannot reach the editor. It finds the program first and on Windows starts only one ending in .exe or .com, refusing batch files, which cmd.exe would let a server's file name run commands through. Each way an editor can fail to start has a plain line that names it and the settings file. The owner checks Notepad and Notepad++ by hand in RD-2.7.
<!-- SECTION:FINAL_SUMMARY:END -->
