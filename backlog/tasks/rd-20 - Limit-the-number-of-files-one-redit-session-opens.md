---
id: RD-20
title: Limit the number of files one redit session opens
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T19:07:54Z'
updated_date: '2026-12-22T03:02:25Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-3.1 review: redit /etc/*.conf on a server of small files sends them all, and with classic Notepad or several_files = windows each opens a window, dozens at once for a screen reader user; thousands of long paths can also pass the frame limit. Add a maximum in proto, checked by redit before sending and by the helper, with a problem line. The owner chooses the number.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit refuses more than 20 files at once before reading any, the protocol refuses an open message with more, and the helper refuses a session beyond 20 at once, each with a pinned line.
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
1. proto: MaxFiles = 20 (owner, 2026-12-21), checked in checkFiles for every message that carries files.
2. redit: readTargets refuses more than MaxFiles files before reading any (TooManyFiles), after the fallback, which takes any number, as the other limits are.
3. Helper: at most MaxSessions = 20 sessions at once (the merged DRAFT-14); begin says why it refused, and the helper says HelperNotOpenedTooMany and sends not-opened, which redit reports.
4. Tests: proto refusal, redit's line with 21 files, the helper's 21st session, output pins. Docs: DESIGN, PROTOCOL, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. proto.MaxFiles = 20 (owner) is checked for every message that carries files (open and content); redit's readTargets refuses more before reading any (TooMany), after the fallback, which still takes any number, as the other limits are; the helper runs at most maxSessions = 20 sessions at once, its own constant (the owner's 20 taken for sessions too, from the merged DRAFT-14), and refuses another with HelperNotOpenedTooMany and not-opened, which redit reports with its NotOpened line, before making a folder or starting an editor. Review: no blockers; its bug is fixed, the stated reason: the session limit caps the sessions and editor windows open at once, not the folders kept from sessions whose connection ended, which a server holding the key can still make 20 at a time until RemoveOld clears them (drafted, DRAFT-27); DESIGN, the comment and PROTOCOL now say so. Should-fixes done: the redit test has a missing file among the 21, so the count is refused before any is read; boundary tests for exactly 20 in proto (TestMostFiles) and readTargets (TestReadMostFiles); the helper test waits for each fake editor, ends its sessions, checks the sessions folder holds 20 entries after the refusal, and opens a 22nd once they end; PROTOCOL names the new not-opened reason and the change without a new version; a fallback test shows 21 files all reach the terminal editor. Nice-to-haves: the helper's line says 20 is the most it runs at once, the changelog's verb, maxSessions its own constant. Not done: checking the count before the choice of computer when several helpers answer. Found on the way: TestHelperSessionsAtOnce first hung, because the 20 sessions ending at cleanup filled the test's line channel; it now ends them itself. Docs: DESIGN, PROTOCOL, CHANGELOG. Tests passed here, in WSL, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit opens at most 20 files at once, refusing more before reading any, the protocol refuses a message with more, and redit-local run runs at most 20 sessions at once, refusing another with a plain line; the terminal-editor fallback still takes any number.
<!-- SECTION:FINAL_SUMMARY:END -->
