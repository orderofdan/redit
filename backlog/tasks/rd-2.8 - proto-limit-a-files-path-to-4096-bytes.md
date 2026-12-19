---
id: RD-2.8
title: 'proto: limit a file''s path to 4096 bytes'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T17:29:21Z'
updated_date: '2026-12-19T22:50:43Z'
labels: []
dependencies: []
parent_task_id: RD-2
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-2.4.2 review: checkFiles limits content but not the length of a file's path, so a path of many megabytes passes until the frame limit. SafeName cuts names in one pass, so this is not a hang, but nothing longer than PATH_MAX can be a real server path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A file whose path is longer than 4096 bytes, the Linux PATH_MAX, is refused by the protocol's checks with a plain message, and a test covers it.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Add a 4096-byte path limit to checkFiles in internal/proto, with an error that gives the path's size rather than the path itself, a case in message_test.go at 4096 and 4097 bytes, and the limit in docs/PROTOCOL.md.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Done (2026-12-19):
- checkFiles in internal/proto refuses a path longer than proto.MaxPathSize, 4096 bytes, with "the open message has a 4097-byte path; a path is at most 4096 bytes". It gives the path's size, not the path, which would be too long to read out. TestBadMessagesAreRefused pins it; TestLongestPath checks that exactly 4096 bytes passes.
- The review found that redit itself could send a longer path: through a deep working folder, as filepath.Abs joins the folder and the name, or through bytes that are not UTF-8, which Printable turns into the three-byte U+FFFD. redit would then refuse its own open message with a problem that says to run it again, for a file it can edit. New: proto.DisplayPath makes a path printable and keeps its last 4096 bytes, starting at a character, so the file's name survives. redit's displayPath uses it; the helper only shows the path. TestDisplayPath covers a deep folder, invalid bytes and a cut inside a character, and checks each result passes the protocol's checks. TestPrintable is new; Printable had no test.
- Not tested: a real working folder deeper than 4096 bytes in WSL; DisplayPath handles any length, so the test is on the pure function.
- Docs: docs/PROTOCOL.md states the limit and the shortening. Nothing else mentions path limits. No CHANGELOG entry, because nobody using redit notices: a real path is never refused, and a path that is shortened is only shown by the helper, which names the file by its base name.
- Review: one bug (the sending side), fixed as above; both should-fix items (the doc and comment claims, and these notes) fixed; the nice-to-haves were taken (MaxPathSize in both tests, a comment on why the limit is in bytes).

Definition of Done item 7 does not apply: people using redit notice no change.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The protocol refuses a file path longer than 4096 bytes, Linux's PATH_MAX, with a plain message that gives its size. redit never sends one: proto.DisplayPath keeps the last 4096 bytes of a longer path, starting at a character, so the file's name stays. Covered by unit tests in internal/proto; nothing for the owner to try.
<!-- SECTION:FINAL_SUMMARY:END -->
