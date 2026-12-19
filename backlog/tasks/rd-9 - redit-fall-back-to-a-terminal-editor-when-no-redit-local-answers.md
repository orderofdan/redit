---
id: RD-9
title: 'redit: fall back to a terminal editor when no redit-local answers'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T23:10:05Z'
updated_date: '2026-12-19T23:40:24Z'
labels:
  - core
milestone: m-1
dependencies: []
ordinal: 36000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When no redit-local answers, redit runs a terminal editor on the server with the same arguments, so git, crontab -e and sudoedit still work when the owner logs in from a computer without redit-local, or from a phone (docs/DESIGN.md, Preparing a server; M2's terminal-editor fallback, brought forward by the owner on 2026-12-19 so that RD-7 can set EDITOR safely). The editor is REDIT_FALLBACK when it is set, else nano, else vi, and never redit itself.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When no redit-local answers, redit says so in one line and runs the fallback editor on the same files, on the same terminal.
- [x] #2 The fallback is REDIT_FALLBACK when set, else nano, else vi; redit refuses a fallback that is redit itself, and says what to do when none is found.
- [x] #3 A wrong key, another version, or any other problem after a redit-local answered still stops with its problem, without the fallback.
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
FindFallback in internal/remote (REDIT_FALLBACK, else nano, else vi, never redit itself), Exec with syscall.Exec, Edit falls back on ErrNoHelper only, new output lines, unit and session tests, a real exec case in the end-to-end test, docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built (2026-12-19):
- When Connect gives ErrNoHelper, Edit says output.Fallback on the terminal and execs the fallback editor with redit's own arguments. This happens before redit's limits of one file, 8 MiB and text only, which belong to the way to redit-local.
- findFallback (internal/remote/fallback.go) takes REDIT_FALLBACK, else nano, else vi. It refuses a fallback that is redit through a symbolic or hard link (os.SameFile), and passes over a nano that is redit.
- execProgram first gives back the signals redit caught, so a signal the caller ignored stays ignored (signal.Reset). It sets REDIT_FALLING_BACK, and a redit started with it says output.FallbackLoop rather than falling back again: sensible-editor with EDITOR=redit cannot loop. A failed exec returns an *fs.PathError, so the line names the program once.
- A signal while redit looks for the fallback cancels.
- A wrong key, another version, and a key on the server that is missing or that others can read still stop with their problems.
- HelperUnreachable is gone.

Tests:
- The output lines are pinned.
- TestFindFallback covers the setting, a missing setting, a symbolic and a hard link to redit, nano, vi, none, and the loop marker. TestFallbackProblem is new. TestExecProgramFails execs a file that cannot run.
- TestEditFallsBack covers the arguments as given, several and missing files, and no fallback.
- TestEditCannotConnect has a new case for another version, which does not fall back. TestEditRefusesFiles is new: redit's limits refuse files once a helper answered, and nothing is sent.
- TestEditThroughSSHD runs a real exec through ssh: a script that writes the file, and a script that starts redit again and gets the loop problem.

Docs: decision 0004 (Update on the fallback editor's status and files), DESIGN (Preparing a server, safe writes, timeouts, M1 instead of M2), PROTOCOL (Timeouts), SETTINGS (REDIT_FALLBACK, sudo, the marker), README, CHANGELOG, .claude/rules/go.md (exit statuses), and the output package comment (the Fallback status word). RD-3 has a note on SUDO_UID and key errors.

Manual check for the owner: with NVDA (or VoiceOver or LINDA), log in to a server without redit-local running and run git commit, crontab -e or sudoedit with EDITOR set to redit. Check that the Fallback line is heard before nano takes the screen, and that leaving nano without saving leaves the commit, crontab or file unchanged.

First review: one blocker (the version case had no test), two bugs (the program named twice, the loop through EDITOR) and seven should-fix items, all fixed as above. Taken from the nice-to-haves: signal.Reset, the signal check before exec, SameFile, the file name first, the noAnswer constant, and the signal-while-connecting check. Kept as is: problems name the fallback by its full path, so the user sees which program to fix, while the Fallback line names it by its short name, so it is quick to hear.

Second review (2026-12-19): one blocker, one bug, five should-fix items. Fixed:
- TestEditFallsBack has a subtest for a signal that comes while redit looks for the fallback: it cancels, exits 1 and starts nothing.
- Bug: the marker was inherited by everything the fallback editor started, so git run from a shell inside vi would have reported a loop. REDIT_FALLING_BACK now holds redit's process ID, which the exec'd editor keeps. Only a redit whose own ID or parent's ID matches is a loop (startedByFallback, tested). A wrapper two or more processes down is not caught, as SETTINGS and DESIGN say.
- FallbackLoop is two sentences.
- The not-writable refusal moved into TestEditRefusesFiles with the nothing-sent check.
- CLAUDE.md's status line is updated.
- The fallback is gone from RD-3's description, and RD-9 is in milestone m-1.
- The end-to-end fallback script exits 3, and the test expects 3.
Taken from the nice-to-haves: the signal comment names SIGHUP and SIGINT, the microsecond window before exec is described in a comment, and nano and vi that are both redit give FallbackIsRedit. DESIGN's package list names the fallback. TestFallbackProblem moved to a file every system builds, with a comment on signal.Reset in TestExecProgramFails.
Not taken: falling back when redit cannot find its home folder. That is a broken account, not a login without redit-local, and the NoHome problem says what is wrong.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When no redit-local answers, redit says "Fallback: FILE opens in nano on this server, because redit-local did not answer." and replaces itself with a terminal editor on the same files: REDIT_FALLBACK when set, else nano, else vi, never redit itself and never in a loop. git, crontab -e and sudoedit then work on a server whose EDITOR is redit when you log in from another computer or a phone. A wrong key, another version or a key problem still stops with its problem. To try it: on a server, run ~/.local/bin/redit FILE without redit-local running. Still for the owner: check with NVDA that the Fallback line is heard before nano takes the screen.
<!-- SECTION:FINAL_SUMMARY:END -->
