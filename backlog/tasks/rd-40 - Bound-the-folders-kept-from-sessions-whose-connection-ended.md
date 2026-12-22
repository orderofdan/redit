---
id: RD-40
title: Bound the folders kept from sessions whose connection ended
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T03:00:04Z'
updated_date: '2026-12-22T16:59:50Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-20: the helper runs at most 20 sessions at once, but a session whose connection drops keeps its folder until RemoveOld clears it after 14 days, so a server holding the key, if it were broken into, could open sessions and drop them without end, filling the sessions folder and opening editor windows. The owner chose on 2026-12-22: once 100 folders from dropped connections are waiting, redit-local refuses new sessions, saying why in a line and a notification, and never deletes an edited copy to make room.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A session whose connection drops marks its kept folder; once 100 marked folders are waiting, redit-local run refuses a new session with not-opened and a line that says why and where they are, and deletes nothing.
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
sessions.go: Session.MarkDropped writes the mark through the folder's os.Root; CountDropped counts marked session folders. helper: finish marks a folder kept because the connection ended; session refuses when CountDropped reaches maxDropped (100). output: HelperNotOpenedDropped. Tests: the mark and the count; the refusal through a real helper; the mark after a dropped connection. Docs: DESIGN, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. A session kept because its SSH connection dropped gets a mark in its folder, an empty file named dropped, created private and never over a file of that name; CountDropped counts marked session folders from the last 14 days, as RemoveOld only runs when the helper starts; and the helper refuses a new session with not-opened and HelperNotOpenedDropped, which also comes as a notification, once 100 are waiting, deleting nothing. The refusal reasons, full, stopping and flooded, are one function, refusal, with the same results as before for the first two. Review: its first bug was about the purpose, not the code: a server that holds the key and misbehaves on purpose can cancel or fail its sessions, which keep unmarked folders, or report them saved, so this bounds dropped connections only; DESIGN, the CHANGELOG and the comments now say exactly that, and the wider question is DRAFT-39, for the owner. Its second bug fixed: DESIGN and the maxSessions comment had said the folders were not bounded. Should-fixes done: the age limit in the count, PROTOCOL's not-opened list, the mark created 0600 with O_EXCL, the line saying which folders count and that they go after 14 days, and a test at one fewer than the most, which opens, then the most, which is refused. Nice-to-haves done: the overshoot by up to 20 sessions together noted in the comment, the line's wording. Not done: one notification per crossing rather than per refusal, in DRAFT-39. Docs: DESIGN, PROTOCOL, CHANGELOG. Tests passed here, in WSL, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local run refuses new sessions, saying why, once 100 folders from dropped connections in the last 14 days are waiting, and deletes none of them.
<!-- SECTION:FINAL_SUMMARY:END -->
