---
id: RD-4.3.2
title: The helper's log, and redit-local log to hear it
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T03:26:05Z'
updated_date: '2026-12-21T05:24:41Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3
ordinal: 61000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The helper writes its lines to a log file in its state folder, so a hidden helper can be heard; redit-local log says the latest lines (owner, 2026-12-20).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The helper's lines also go to a log file that does not grow without end, and redit-local log says the latest of them.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. core.LastLines: the last n lines of the old and the current log.
2. local/log.go: LogFile beside the sessions folder; helperLog, an io.Writer that adds each line with its time, opening and closing the file each time, and moves it to redit-local.log.1 past 1 MiB; tee writes to the console and the log.
3. Run writes every line to the log too, and says once at start when the log cannot be written.
4. redit-local log says the latest 20 lines.
5. Output wording, tests, docs (DESIGN, safety rule, README, usage, CHANGELOG).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-21, built. core.LastLines takes the last n lines of the log's two parts. local/log.go: LogFile is redit-local.log beside the sessions folder on every OS (one rule rather than ~/Library/Logs on macOS, as the research suggested, so doctor, the docs and the owner have one place to look). helperLog is an io.Writer that adds each line with output.LogLine's time ('Saved: a.conf. At 14:05 on 21 December 2026.', the time last so the status word stays first), opening and closing the file for each line, made with writePrivateFile when new (the private access list on Windows, 0600 elsewhere) and appended with a sync; past logLimit (1 MiB) it renames the log to .1 first, and when Windows refuses because another program holds it, it tries again at the next line. tee writes to the log and the console, each even when the other fails. Run wraps its out and errs with logged(), which says LogNotWritten once on the console when the log cannot be made and goes on without it. redit-local log (RunLog) says the latest 20 lines, oldest first, or LogEmpty; extra arguments give LogUsage. No new dependency. Tests: TestLastLines, TestHelperLog (empty, the time, starting again past a small limit, the latest lines across both parts), TestTee (console gone, log broken), TestRun checks the Ready line reaches the log, TestMainUsage, TestLogLines and the usage wording. Live on this PC with scratch folders: redit-local run without a key said its problem, and redit-local log read it back with the time. Docs: DESIGN (the commands, the log, the helper's write rule, the M3 status), .claude/rules/safety.md (the helper may write its own log, which is private), README step 4, the usage line, CHANGELOG.

2026-12-21, after two reviews, this replaces the description above where they differ. The log is opened by openLog, per OS, which makes it private and opens it to add to its end in one step (O_CREATE|O_APPEND at 0600 on Unix; on Windows CreateFile with OPEN_ALWAYS, the private access list, append-only access and read and write sharing, through createPrivate, which writePrivateFile shares), so two processes opening it at once both get it; lines are not synced. helperLog.add moves the log to .1 past the limit; when the move keeps failing, at twice the limit it truncates the log and starts it with LogStartedAgain, so it never grows without end. helperLog says its first failure once, through a problem callback that logged() points at the console, and tee ignores the log's error, so the console always hears the line and a broken log is not reported as a terminal error. Messages name the file once and give its cause, the innermost error without a full stop (output.cause, now also used by EditorNotStarted, whose wording did not change); without a file, they say redit-local cannot find where its log belongs. core.TextLines is shared by the log and LastLines. Tests: TestRunLog, TestLogStaysSmall (more than ten moves aside, two files, under twice the limit), TestLogCannotMove (a folder named .1), TestLogHeldOpen (Windows: held open, moved after), TestAppendLogTogether (eight at once; it failed with a sharing violation before openLog), TestTee (console gone; a broken log said once), TestLogIsPrivateOnWindows and TestLogIsPrivateOnUnix, TestLastLines with t.Run, TestLogLines through checkLines with a wrapped PathError and a reason worded by Windows ('Empty: ' added to checkSpoken). Review findings skipped: merging output.reason into cause, since reason's 25 callers word other errors, such as exec's, by their PathError on purpose and their pinned wording would change; only the log messages and EditorNotStarted use cause. Docs also: DESIGN (the 2 MiB cap), docs/research/login-and-notifications.md (Update 2026-12-21).

Definition of Done item 5 does not apply: the log is the helper's own file on this computer, and nothing here writes a server file.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local run now writes every line it says to redit-local.log beside the sessions folder, with the time after each line, and redit-local log says the latest 20 lines. The log is private, stays under about 2 MiB by moving its old lines to redit-local.log.1, and starts again in place if that move keeps failing; a broken log is said once in the helper's window. Try it: run redit-local run, stop it, then run redit-local log. Still to check by the owner: how NVDA reads redit-local log's lines.
<!-- SECTION:FINAL_SUMMARY:END -->
