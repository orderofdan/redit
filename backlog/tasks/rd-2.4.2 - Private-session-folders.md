---
id: RD-2.4.2
title: Private session folders
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T16:59:00Z'
updated_date: '2026-12-19T18:37:32Z'
labels:
  - local
milestone: m-1
dependencies: []
parent_task_id: RD-2.4
ordinal: 26000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Each session gets a new folder under the sessions folder, readable only by the owner (mode 0700 on Unix, an access list on Windows), and each file of a session its own subfolder holding the file under its safe name (core.SafeName), so two files never share a path. A finished session's folder is deleted; a cancelled or failed one is kept and its path reported; folders older than 14 days are removed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Session folders are readable only by the owner, on Windows through an access list.
- [x] #2 Two files of one session never share a path, even with the same name or names that differ only in case.
- [x] #3 Remove deletes a session's folder, and RemoveOld removes session folders made more than 14 days ago, going on past any it cannot remove.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. internal/local/sessions.go: NewSession makes a new folder under the sessions root, named by time and random digits, created exclusively, with one numbered subfolder per file holding it under core.SafeName of its base name; Write, Read (refusing more than 8 MiB), Remove; RemoveOld deletes session folders older than 14 days.
2. Private per system: private_unix.go makes folders with mode 0700 and files 0600; private_windows.go creates each session folder with a protected access list (D:P(A;OICI;FA;;;SID) for the current user), which its subfolders and files inherit.
3. The sessions root per system: %LOCALAPPDATA%\redit\sessions, ~/Library/Application Support/redit/sessions, $XDG_STATE_HOME/redit/sessions (default ~/.local/state).
4. Tests: layout and same names, the access list read back on Windows and the modes on Unix, removal, old folders.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/local/sessions.go: NewSession makes the sessions root, then a session folder named by the UTC time and four random bytes (20261219-153000-1a2b3c4d), created exclusively and privately, then opens it as an os.Root and makes subfolders 1, 2 and so on, each holding its file under core.SafeName of the server path's base name. Everything below the session folder goes through the os.Root (Mkdir, WriteFile, Open), with names such as 1/hosts, so no name from the server and no link an editor leaves can lead outside it. If filling the folder fails, the folder is removed. Write writes 0600; Read refuses more than 8 MiB; Close lets go of a kept folder; Remove deletes it. RemoveOld deletes session folders whose name says they were made more than 14 days ago (a folder exactly 14 days old stays), leaves anything else, goes on past folders it cannot remove, and returns every failure joined; a missing root is fine. The age comes from the name, because editing a file inside a subfolder does not change the session folder's modification time.

private_unix.go makes the folder with Mkdir 0700, then Chmod 0700 against the umask. private_windows.go creates it with CreateDirectory and a security descriptor from SDDL O:SID D:P(A;OICI;FA;;;SID), where SID is the current process token's user: owned by the user even when elevated, protected from what the parent grants, full control for that user only, inherited by subfolders and files. Creating it with the descriptor leaves no moment in which others could open it. A file an editor writes elsewhere and moves in keeps its own access list (user, SYSTEM, Administrators), noted in DESIGN.

root_windows.go uses %LOCALAPPDATA% through os.UserCacheDir, root_darwin.go ~/Library/Application Support through os.UserConfigDir, root_other.go XDG_STATE_HOME when absolute, else ~/.local/state.

core.SafeName now cuts a name longer than 150 UTF-16 units, keeping an extension of up to 16, in one pass, before trailing dots and spaces are repaired, so a cut never leaves a name Windows would change.

Tests: a table of names (same names, names differing in case, a reserved name, .., ., /, a backslash path, a/../../b, a 300-character name), each in its own numbered subfolder and writable; two sessions at the same second; write, read, the size limit, remove; a fill that fails; RemoveOld with old, recent, boundary and foreign entries, and on Unix past a folder it cannot remove; on Windows the folder's descriptor read back is exactly O:SID D:P(A;OICI;FA;;;SID), and a file inside is owned by the SID with one entry for it; on Unix with umask 0 the folder is 0700 and the file 0600; an existing folder is refused; the sessions root and settings file per system with t.Setenv (LOCALAPPDATA and APPDATA; HOME on macOS; HOME, XDG_CONFIG_HOME and an absolute, relative or empty XDG_STATE_HOME on Linux). SafeName: cuts with and without an extension, in UTF-16, a long extension, a cut ending in a space, one ending in a dot, and a 1 MiB name. Run on Windows and in WSL with the race detector. The one-line RemoveAll after a failed fill has no test, since nothing short of fault injection makes fill fail in a fresh private folder.

golang.org/x/sys is now a direct dependency (it was already indirect, through x/term). Docs: DESIGN (Files on your computer).

Two reviews. The first found 1 blocker, 2 bugs, 4 should-fix and 5 nice-to-have; the second 1 bug, 4 should-fix and 5 nits. All are fixed as described above, except two that became tasks: a path length limit in the protocol, and keeping a session the helper still has open out of RemoveOld (a note on RD-2.4.4). Criterion 3 was narrowed to Remove and RemoveOld; keeping or deleting a folder and naming its path is RD-2.4.4's criterion.

Definition of Done: item 2, verify --fast passes, and the full verify's dead-code step waits for RD-2.4.4, as recorded on RD-2.3.4. Item 4 does not apply: this task prints nothing. Item 5 does not apply: no server file is written here, and keeping the edited copy is RD-2.4.4's criterion. Item 7: nothing users see yet; the changelog entry comes with RD-2.4.4.

Update 2026-12-19, after CI: GitHub's Windows runner runs as the built-in Administrator, whose SID Windows writes as the alias LA in SDDL, and a file made there is owned by the Administrators group, the elevated token's default owner. TestSessionIsPrivateOnWindows compared SDDL text and required the file's owner to be the user, so it failed there though the access lists were right. It now reads the owner and each access entry as security identifiers: the folder is owned by the user, protected, and allows that user alone with full access; a file inside allows that user alone. The file's owner is no longer checked, since it comes from the process's token and does not widen who can read the file. The earlier note that a file inside is owned by the SID held only for a user who is not elevated.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local makes one private folder per session: on Windows owned by the user with an access list for that user only, elsewhere mode 0700. Each file has its own numbered subfolder and keeps its real name, made safe for Windows and cut to 150 characters. All file access goes through os.Root, and folders kept after a cancel or failure are removed 14 days after they were made.
<!-- SECTION:FINAL_SUMMARY:END -->
