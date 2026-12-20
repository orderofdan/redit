---
id: RD-7.3
title: setup offers EDITOR and VISUAL
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T23:55:50Z'
updated_date: '2026-12-20T00:42:32Z'
labels:
  - core
dependencies: []
parent_task_id: RD-7
ordinal: 39000
---

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 setup lists the startup file change with the others, asks, writes it only when agreed, changes nothing on a second run, and says why when it cannot offer it; the end-to-end test shows a login through sshd gets VISUAL and EDITOR.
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
planStartup in setup after the key: ProfileFor and SetProfileBlock on what the probe found, a Change line or a Skipped line saying why, StartupChange in the install. Output lines pinned. The scripted probe answer holds the right block already, so existing tests ask nothing new; the real-script tests and the end-to-end test ask five changes, and the end-to-end test checks a login shell gets EDITOR.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
setup's planStartup runs after the key question.
- It chooses the file with core.ProfileFor, builds the text with core.SetProfileBlock, and asks with output.ChangeStartup (add, or replace setup's lines).
- When it cannot offer the change, it says a Skipped line (a new status word) with the reason and the manual step, and goes on. The reasons are an unknown or unseen shell, a path to redit with a space or another character callers split, and a file that is unreadable, larger than 256 KiB, not plain text, or with broken markers.
- The server's ServerChanged and ServerNotInstalled lines now say 'a file setup changes or wrote' rather than 'the key or redit'.

Tests:
- TestSetupStartup covers a new block, declining, replacing setup's old block, and the five skip reasons, on scripted answers.
- The scripted probe answer already holds the right block, so the existing tests ask nothing new.
- fakeSSH sets SHELL=/bin/bash.
- TestSetupThroughSSH, with a home whose name has a space, now expects the skip and four changes.
- TestEditThroughSSHD asks five changes and checks that "$SHELL" -l on the server has VISUAL and EDITOR set to redit.

Docs: DESIGN (Preparing a server), README (Trying it), CHANGELOG, CLAUDE.md (status), and docs/research/shell-startup-files.md.

Correction after RD-7's reviews: TestSetupStartup now has twelve cases:
- a new block;
- declining;
- setup's old block replaced;
- redit declined (StartupNoRedit);
- ~/.redit left open (StartupDirOpen);
- an unknown shell;
- an unreadable file;
- an unwritable file;
- a file too large;
- a broken block;
- a NUL byte;
- Windows line endings.
Each install case checks that the script carries the probe's checksum as the file's 'was'. TestSetupStoppedAtQuestion checks that no Skipped line follows a stop. The end-to-end test shows the criterion with "$SHELL" -l -c over ssh, which reads the same files as an interactive login, and runs setup a second time to get Unchanged.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
setup asks to set VISUAL and EDITOR in the login shell's startup file, and skips with a reason where it cannot. See RD-7's summary.
<!-- SECTION:FINAL_SUMMARY:END -->
