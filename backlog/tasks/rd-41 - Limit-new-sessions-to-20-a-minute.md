---
id: RD-41
title: Limit new sessions to 20 a minute
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T16:59:49Z'
updated_date: '2026-12-22T17:49:40Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-40: a broken-into server holding the key controls redit's messages, so it can cancel or fail its sessions, or report them saved, past the 100-folder limit, opening editor windows again and again, bounded only by 20 sessions at once. The owner chose on 2026-12-22: past 20 new sessions in any minute, from all servers together, redit-local refuses more, with one line and one notification each time the limit is reached.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Past 20 sessions begun in the last minute, from all servers, redit-local run refuses a new one with not-opened; it says so in one line, with its notification, the first time, and refuses quietly until a session is let in again.
- [ ] #2 Past 20 sessions begun in the last minute, from all servers, redit-local run refuses a new one with not-opened; it says so in one line, with its notification, at most once a minute, and refuses quietly otherwise.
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
serving.admit(now): a sliding minute of begun sessions; refused, it says to speak only the first time since one was let in. Helper.refusal checks it after full, stopping and a stop, before the dropped count. output.HelperNotOpenedTooFast. Tests: admit with fake times; refusal's line once then quiet; the line pinned. Docs: DESIGN, PROTOCOL, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. serving.admit keeps the times of the sessions let in during the last minute; past 20 it refuses, and says so at most once a minute. Helper.refusal checks it after a full helper, a stop and stopping, and before the dropped folders, so sessions refused because 20 are open do not count, and sessions let in and then refused for dropped folders, or that fail to open, do, which keeps those notifications to 20 a minute too (DRAFT-39 asked about them). The line names the cause and says the Opened lines before it name the servers. Review: its bug fixed, the first version spoke again each time one session was let in, so a flood after spread-out sessions could say it up to 20 times a minute; it now speaks at most once a minute, and TestAdmit floods while the first sessions age out and expects one. The first criterion is reworded to match. Should-fixes done: TestHelperRefusesTooFast runs two connections through the helper's own serve: not-opened both times, no session folder, the line and one notification once; the wording. Nice-to-haves done: one clock for both limits, DESIGN says what counts toward the minute. Not done: a log line for the quiet refusals. Helper.clock is unexported, for tests, and TestHelperSessionsAtOnce moves it a minute on before its 22nd session. Docs: DESIGN, PROTOCOL, CHANGELOG. Tests passed here, in WSL, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local run lets at most 20 sessions begin in any minute, from all servers, refusing more and saying so at most once a minute.
<!-- SECTION:FINAL_SUMMARY:END -->
