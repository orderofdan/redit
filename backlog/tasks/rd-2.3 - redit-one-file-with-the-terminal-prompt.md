---
id: RD-2.3
title: 'redit: one file with the terminal prompt'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:14Z'
updated_date: '2026-12-19T18:28:32Z'
labels:
  - remote
milestone: m-1
dependencies:
  - RD-2.1
  - RD-2.2
parent_task_id: RD-2
ordinal: 12000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
cmd/redit and internal/remote: find the socket, run the handshake, send one file, prompt on /dev/tty in raw mode, and write in place only when applied and changed, with the private copy of the original (decision 0004).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Enter applies and C, Escape or Ctrl+C cancel, and the terminal mode is restored on every exit path.
- [x] #2 Cancel, SIGHUP, SIGTERM and every error leave the file untouched and exit 1.
- [x] #3 An applied change is written in place, keeping the file's inode, mode and owner.
- [x] #4 When nothing changed, redit asks whether the user saved before finishing.
- [x] #5 A file the user cannot write gets a message naming sudoedit.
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
Split into four subtasks: the messages redit prints (internal/output), writing a file in place with a private copy, the terminal prompt in raw mode with signals, and finding the socket plus the session flow and cmd/redit. Linux-only code is tested in WSL with go run ./internal/dev wsl and in CI.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the RD-2.1 review: internal/proto returns ErrWrongKey, *VersionError, ErrClosed, *RemoteError, *FrameSizeError and ErrBadMessage with plain lower-case reasons. The output package maps each to a line that starts with a status word, names the program at fault and says what to do next (for a wrong key: run redit-local setup for this server again, or check what listens on the helper's port). Set connection deadlines (docs/PROTOCOL.md, Timeouts). If the session messages' fields change, update docs/PROTOCOL.md in the same task.

From the RD-2.2 review: core's reasons ('no file was named', 'it has a NUL byte, so it is not a text file', 'it is larger than 8 MiB', the option refusal) are lower-case reasons; the output package adds the status word, the file's name and the next step, for example 'Problem: nginx.conf has a NUL byte, so it is not a text file. redit edits text files only.' For an edited copy refused by core.Decide, the next step is to save it as UTF-8 and press Enter again; the helper keeps the copy.

All criteria are met and tested in the subtasks: the prompt and terminal restoring in RD-2.3.3 (pseudo-terminal tests), the write in place keeping inode, mode and owner in RD-2.3.2, cancel, signals and errors exiting 1 untouched, the question when nothing changed, and the sudoedit hint in RD-2.3.4 (session tests in WSL). Docs and changelog were updated in each subtask and RD-2.4.4.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit edits one file through the helper with the terminal prompt, writing only when applied and changed, in place.
<!-- SECTION:FINAL_SUMMARY:END -->
