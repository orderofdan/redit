---
id: RD-71
title: Keep a short history of recent sessions in redit-local
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T06:07:56Z'
updated_date: '2026-12-24T09:34:48Z'
labels: []
dependencies: []
ordinal: 104000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's choice, 2026-12-24, from the outside review of 2026-12-23. redit-local says each session's end as it happens; a user who missed it, or wants to check later, has only the log. Keep the last few dozen session ends, such as 'Saved: nginx.conf on web1, 4:32 PM.', and let a command read them back, newest first, in the same words. Decide where it lives (beside the log), how many it keeps, and whether it is part of redit-local sessions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local keeps the recent sessions' ends and a command reads them back, newest first, in the words the helper said, with the time, tested.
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
Take the session ends from the helper's log, which already keeps every line with its time in two parts: a new command, redit-local history, says the latest 50 lines that begin as HelperFinished and HelperKept do, newest first. No new file.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Choices: no new file. The helper's log already keeps every line it says with its time, in two parts up to about 2 MiB, so redit-local history takes from it the lines that begin as a session's end does (HelperFinished and HelperKept share the prefixes with output.IsSessionEnd), the latest 50, newest first. It is a command of its own, redit-local history, beside redit-local log, because redit-local sessions lists folders that still hold copies, while history lists ends, most of which left nothing behind. 50 is a few dozen, as the description asks, and readable at once by a screen reader; it reaches as far back as the log. Not listed: a session that never opened (only its Problem line) and one open when redit-local run was killed, which has no end; DESIGN.md says so. Kept lines are said as the helper said them, so their 14 days and path may be out of date; that is the AC's 'in the words the helper said'.

Review: no bugs; five should-fixes done: the end prefixes are constants shared by the builders and IsSessionEnd; TestIsSessionEnd checks every other line redit-local run can say; DESIGN's log example said 'Saved: a.conf.', now 'Saved a.conf.'; TakesNothing(command) replaces LogUsage and the copied HistoryUsage; these notes. Nice-to-haves done: TestRunHistory checks that the old part of the log holds the earliest end said, Main's comment reflowed. Drafts: TakesNothing for the other commands without arguments; reading the log so a move aside meanwhile loses nothing. core.LastLines became core.LogLines, since both commands now take the whole log.

Tests: TestRunHistory, TestIsSessionEnd, TestMainUsage, the pinned lines in output. Docs: README step 4, DESIGN.md command list and log bullet, CHANGELOG, LocalUsage and Main's comment.

DoD 5: history only reads the log; no file is written.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local history says how the latest 50 sessions ended, newest first, each line as redit-local run said it with its time, taken from its log. For the owner: after a few edits, run redit-local history and listen with NVDA.
<!-- SECTION:FINAL_SUMMARY:END -->
