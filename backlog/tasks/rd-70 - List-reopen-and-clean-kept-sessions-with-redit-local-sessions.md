---
id: RD-70
title: List, reopen and clean kept sessions with redit-local sessions
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T06:07:55Z'
updated_date: '2026-12-24T08:59:31Z'
labels: []
dependencies: []
ordinal: 103000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's choice, 2026-12-24, from the outside review of 2026-12-23. Kept session folders (after a cancel, a failure or a dropped connection) are only reachable by browsing the sessions folder. Add redit-local sessions to list them, one per line, newest first, with each file's name, server and when it began; a way to open a kept session's copies in the editor again; and a way to remove one or all, asking first. Wording for a screen reader, as the other commands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local sessions lists kept sessions, one per line, newest first, with each file's name, server and time, tested.
- [x] #2 A kept session's copies can be opened again in the chosen editor, and one or all can be removed after a question, tested without a real editor.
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
1. The helper writes an about file in each session folder: written first, and again when its copies are kept. 2. redit-local sessions lists, opens and removes kept sessions through one os.Root per folder. 3. Output lines pinned; tests with the fake editor; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Design: each session folder gets an about file (JSON: host, paths, open, kept as a stable word), which fill writes before the copies' folders, so a folder that cannot be described opens nothing, and which keep writes again when the copies stay; redit-local run clears open marks at its start, after listenAlone made it the only run. A folder from before RD-70 has no about and is named by the first file in each numbered folder; one without it made in the last minute is taken as open. The command reads each folder through its own os.Root and takes each copy by the name fill gave it (copyName, shared), so a swap file an editor leaves beside a copy is never listed or opened. The removal question uses setup's answerReader with the context, so Ctrl+C stops it, and the shared yes(), so y or yes agrees in both. No new dependency.

Review: one blocker, four bugs, eight should-fixes, all handled. The kept reason is a word, not output.KeptBecause's order; a failed first Describe fails the session; the editor's own problem is said (LaunchError.Problem); a declined or stopped question says Kept or Cancelled; remove all with only open sessions says so; counts are singular for one; the list test takes its expectations from the fixture; README step 4 no longer splits the login sentences; Main's comment names sessions. The blocker, the untested partly-opened path: the path now calls keep, the same function finish calls, which TestHelperSession covers for each reason; the partly-opened start itself (a later start failing after the first succeeded) has no seam to trigger and stays covered only by reading. Skipped: doctor's session-folder count keeps its own wording, and pointing HelperKept and doctor at redit-local sessions is a draft, since it changes lines users already hear. The Windows rename-while-reading race the reviewer suspected leaves a session marked open, the safe direction, until the next start.

Tested: TestSessionsList, TestSessionsBeingMade, TestSessionsRemove, TestSessionsRemoveNothing, TestSessionsProblems, TestSessionsOpen with the test binary as the editor, TestSessionsCommand through Main, TestClearOpen, TestSessionsNotRead on Unix, TestNewSession and TestHelperSession for the about file, TestSessionsLines for every line. Docs: README step 4, DESIGN.md (command list and the sessions bullet), CHANGELOG, LocalUsage and Main's comment. For the owner: run redit-local sessions after cancelling an edit, then open and remove it with NVDA.

DoD 5: redit-local sessions never writes a server file; it removes only session folders the owner agreed to remove, never an open one. WSL could not start on this PC (Wsl/Service/E_UNEXPECTED, with 1.5 GB of memory free), so the Linux, macOS and FreeBSD runs of TestSessionsNotRead and the rest are CI's.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local sessions lists the sessions whose copies were kept, newest first, with each file's name, its server and when it began; redit-local sessions open NUMBER opens a session's copies in the chosen editor again, and remove NUMBER or remove all removes them after asking, never one that is open. Each session folder now says what it is in a file named about. For the owner: cancel an edit, then run redit-local sessions, open 1 and remove 1, and listen to each line with NVDA.
<!-- SECTION:FINAL_SUMMARY:END -->
