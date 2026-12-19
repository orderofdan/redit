---
id: RD-2.4
title: 'redit-local run: the helper with a configured editor'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:15Z'
updated_date: '2026-12-19T18:28:33Z'
labels:
  - local
milestone: m-1
dependencies:
  - RD-2.1
  - RD-2.2
parent_task_id: RD-2
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
cmd/redit-local and internal/local: listen on 127.0.0.1, run the handshake, write each file into a new private session folder keeping its name, launch the configured editor explicitly, and return the content when asked. Settings are TOML, documented in docs/SETTINGS.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The helper listens only on 127.0.0.1 and serves nothing before the handshake.
- [x] #2 Session folders are readable only by the owner, on Windows through an access list.
- [x] #3 The editor is launched with its exact configured command and the file's real path, never by file type.
- [x] #4 A failed or cancelled session keeps the folder and reports its path; a finished one deletes it.
- [x] #5 Built-in rules exist for classic Notepad and Notepad++, and an unknown setting key is an error that names it.
- [x] #6 The helper listens on port 23348 by default, the port can be changed in the settings, and a port that is taken or reserved by Windows gets a message that says so and names the fix.
- [x] #7 Two files of one session never share a path in the sessions folder, even when their safe names match or differ only in case, as with the two override.conf files of systemctl edit a b.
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
Split into four subtasks: settings (TOML, strict, documented in docs/SETTINGS.md, with the built-in editor rules), private session folders (one subfolder per file, an access list on Windows), launching the editor, and the helper itself with cmd/redit-local run. Each is tested with fakes; the end-to-end test is RD-2.6.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the RD-2.1 review: internal/proto returns ErrWrongKey, *VersionError, ErrClosed, *RemoteError, *FrameSizeError and ErrBadMessage with plain lower-case reasons. The output package maps each to a line that starts with a status word, names the program at fault and says what to do next (for a wrong key: run redit-local setup for this server again, or check what listens on the helper's port). Set connection deadlines (docs/PROTOCOL.md, Timeouts). If the session messages' fields change, update docs/PROTOCOL.md in the same task.

From the RD-2.2 review: give each file of a session its own subfolder (or another scheme), so two files named override.conf, or names that differ only in case on Windows, never overwrite each other. Use core.SafeName for the file's name.

All criteria are met and tested in the subtasks: settings and rules in RD-2.4.1, private session folders and distinct paths in RD-2.4.2, the launch in RD-2.4.3, and the helper, its port and keeping or deleting copies in RD-2.4.4. Each subtask had two reviews.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local run serves redit with the configured editor: strict settings, private session folders, a safe launch, and a helper that keeps the user's edited copy on every end but a save or no change.
<!-- SECTION:FINAL_SUMMARY:END -->
