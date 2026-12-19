---
id: RD-2.3.3
title: The terminal prompt
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T15:19:29Z'
updated_date: '2026-12-19T16:16:10Z'
labels:
  - remote
milestone: m-1
dependencies: []
parent_task_id: RD-2.3
ordinal: 22000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit asks on /dev/tty in raw mode: Enter applies, C, Escape or Ctrl+C cancel, and the terminal's mode is restored on every exit path. SIGHUP, SIGTERM and SIGINT count as cancel. Output goes to /dev/tty and errors to stderr, never stdout. Tested through a pseudo-terminal in WSL and CI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Enter applies and C, Escape or Ctrl+C cancel, and the terminal mode is restored on every exit path.
- [x] #2 A value on the stop channel, and the end of the terminal's input, cancel, stop the reader and restore the terminal.
- [x] #3 Keys typed before the question do not answer it, and keys typed after the answer reach the next program to read the terminal.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. internal/core/keys.go: Answer reads a chunk of terminal input in raw mode: Enter applies; C, Ctrl+C and Escape cancel; an escape sequence such as an arrow key, and other keys, are ignored.
2. internal/remote/prompt.go: Ask puts the terminal in raw mode, reads keys in a goroutine, and waits for an answer, a signal (cancel) or the end of input (cancel); the terminal mode is restored on every path before it returns.
3. Dependency: golang.org/x/term for raw mode, with golang.org/x/sys, which it needs and the pty tests use.
4. Tests: core's key table; Ask through a pseudo-terminal on Linux, in WSL and CI: each key, a signal, the end of input, and the terminal mode restored after each.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/core/keys.go: AnswerOf reads one chunk of raw input: Enter (CR or LF) applies; c, C, Ctrl+C and a lone Escape cancel; an escape sequence (CSI with its parameters, SS3, or ESC and one byte, such as Alt+c) is skipped, because a terminal sends an arrow as one chunk starting with Escape; other keys decide nothing. internal/remote/prompt.go: Ask makes the terminal raw with golang.org/x/term, reads chunks in a goroutine, and waits for an answer, a value on the stop channel (signals; the session wires signal.Notify in RD-2.3.4) or the end of input (EOF, a closed file, or EIO, which a pseudo-terminal returns once its other end is gone); it restores the mode on every path, and a restore that fails because the terminal is gone is not an error. Surprise: after the other end closes, restoring the terminal fails with EIO, found by the end-of-input test in WSL. New dependency: golang.org/x/term v0.49.0 for raw mode, as DESIGN planned, with golang.org/x/sys v0.51.0, which it needs and which the pseudo-terminal tests use directly (/dev/ptmx, TIOCSPTLCK, TIOCGPTN, TCGETS). Tested: 18 key cases in core; through a real pseudo-terminal in WSL, each key, an arrow before Enter, ignored keys before C, a signal and the end of input, each with the terminal back in line mode (ICANON and ECHO) afterwards, and a file that is not a terminal; ten runs in a row with the race detector passed. The prompt tests are Linux-only and run in CI's Linux job and through go run ./internal/dev wsl. Docs: DESIGN (keys, signals, end of input), CLAUDE.md (check CI after each push, after the macOS failure RD-1.7 fixed).

Review: 1 blocker, 2 bugs, 6 should-fix, 5 nice-to-have; all done. Blocker: criterion 2 was split; this task keeps the stop channel and the end of input, and RD-2.3.4 gets a criterion for real SIGHUP, SIGTERM and SIGINT with exit 1, and a note on crontab's ignored SIGINT. Bug one, which I had also spotted: the reader kept reading after the answer, and tty.Fd() had put the file in blocking mode, where a deadline cannot stop a read. Now the descriptor is reached through SyscallConn and Control (withFD), the reader stops at the first answer, and on stop a read deadline ends the read and Ask waits for the reader before restoring the mode; tests ask twice on one terminal, check that a line typed after the answer reaches the next reader, and ask again after a signal. Bug two: keys typed before the question are discarded with TCFLSH/TCIFLUSH (Linux, in flush_linux.go; other systems do nothing) before raw mode, tested with a stale Enter. Should-fix: core pins the right arrow (CSI and SS3) and a device-attributes reply ending in c; a chunk of several keys is a paste or keys typed ahead and decides nothing (DESIGN says so); DESIGN and a dated update in docs/research/editor-callers.md explain why keys are read in chunks; the per-key sleep is gone, since tests now type one key per question; waitForRaw waits up to five seconds, like result; a failed restore joins the error rather than being dropped, and the doc comment says Ask always stops its reader. Nice-to-haves: Escape twice cancels, keypad Enter (ESC O M) applies, Answer has a String method; the CLAUDE.md line on checking CI after a push came from RD-1.7's lesson and is named there too. Not tested: the 'read the terminal' error path and a failed restore on a live terminal, which a pseudo-terminal cannot provoke. Tests: 23 key cases in core; on a real pseudo-terminal in WSL, each key, two questions in a row, later input left alone, a stale Enter, a signal, the end of input, and a file that is not a terminal, run five times with the race detector.

Definition of Done item 5 does not apply: the prompt writes no file. Item 7: the prompt reaches users with RD-2.3.4.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
remote.Ask asks on the terminal in raw mode: Enter applies; C, Escape or Ctrl+C cancel; arrows and pastes are ignored. It discards keys typed before it, stops reading at the answer, cancels on a stop signal or the end of input, and restores the terminal on every path, so the next program to read the terminal gets its keys. Tested through a real pseudo-terminal in WSL.
<!-- SECTION:FINAL_SUMMARY:END -->
