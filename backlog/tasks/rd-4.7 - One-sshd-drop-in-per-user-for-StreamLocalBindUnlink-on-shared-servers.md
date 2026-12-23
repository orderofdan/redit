---
id: RD-4.7
title: One sshd drop-in per user for StreamLocalBindUnlink on shared servers
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T01:05:21Z'
updated_date: '2026-12-23T01:37:04Z'
labels: []
dependencies: []
parent_task_id: RD-4
ordinal: 80000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner, 2026-12-22: on a server several people use, setup's single /etc/ssh/sshd_config.d/90-redit.conf holds one user's Match block, so for a second user the probe sees it and never offers the change, doctor says it is there, and the script would say overridden. Each user gets a file of their own, named for the user, and the probe and doctor look at that user's file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On a server where another user already has setup's drop-in, setup offers and makes the change for this user in a file of their own, and doctor reports this user's file; the user's earlier drop-in at 90-redit.conf, from before, is still recognised.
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
core: UnlinkDropIn(user) is 90-redit-USER.conf; the probe reports yes for the user's own file, or the earlier 90-redit.conf when it holds Match User USER; the root script writes the user's file. output: lines name the user's file; doctor names the user. Tests: the probe part in sh with another user's file and the earlier file, the script, pins. Docs: DESIGN, README, SETTINGS, safety and tests rules, decision 0016 Update, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22 at the owner's request. Each user's drop-in is /etc/ssh/sshd_config.d/90-redit-NAME.conf; the user's name is checked first (no pattern character), so it is also a plain file name. The probe says yes for the user's own file, or the earlier shared 90-redit.conf when a line of it is exactly Match User NAME, read as plain text (grep -xF); a user ID without a name, or a folder the user may not enter, is not known. The root script writes the user's own file, so another user's earlier file does not stop it. doctor names the user rather than the file, since the probe cannot say which of the two it found; the criterion's 'reports this user's file' is met that way. Review: bugs fixed: the earlier file's Match line was read as a pattern, so a name with a dot could match another user's; an empty name gave 'not there for ,'. Should-fixes done: the changelog's repeated clause; the script tests use the per-user file, with a case where another user's earlier file is there; the probe test's comment; nice-to-haves done: the folder quoted in the probe, near-miss cases (a longer name, a pattern). Tests: the probe part in sh on temporary folders, the script in sh, pins, verify, WSL with the end-to-end tests. Docs: DESIGN, README, safety and tests rules, decision 0016 Update, CHANGELOG; SETTINGS has nothing on this change. The owner's server keeps its earlier 90-redit.conf, which still counts for the owner.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
On a server several people use, each user's StreamLocalBindUnlink change is a drop-in of their own, 90-redit-NAME.conf, and the earlier shared file still counts for the user it names.
<!-- SECTION:FINAL_SUMMARY:END -->
