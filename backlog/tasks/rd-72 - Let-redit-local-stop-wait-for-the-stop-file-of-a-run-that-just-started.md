---
id: RD-72
title: Let redit-local stop wait for the stop file of a run that just started
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T09:04:34Z'
updated_date: '2026-12-24T09:18:41Z'
labels: []
dependencies: []
ordinal: 109000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CI on Windows failed once (run 51547118601, TestNoConsoleAtLogin): redit-local stop connected to a redit-local run that had started listening but was still writing its stop file, which Windows had open without sharing, and said the run has no stop file. A user who runs stop right after starting run meets the same. The run should write the file under a new name and rename it, so it is never seen half written or held, and stop, once a run answers, should read the file again for a short while before it says there is none.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local stop reads the stop file's secret after its handshake passed, so a run that just began listening, or one whose predecessor was killed, is stopped, tested.
- [x] #2 redit-local run writes its stop file before it serves, which the read relies on, pinned by a comment in Run.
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
Read the secret in stopper.ask after the handshake; keep reading the port before connecting; comment in Run that keepStopSecret comes before Serve; test ask with a file written after the connection; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
First version wrote the file under a new name with a rename and had stop poll for two seconds. The reviewer showed that the handshake cannot pass before Serve, and Run writes the file before Serve, so a read after the handshake always finds the answering run's whole file; that also covers a file a killed run left, which the polling missed, and Ctrl+C has no wait to cut. The rename and the polling were removed; safety.md needs no change. Test: TestStopReadsSecretAfterHandshake writes the file after connecting, over a stale one, and expects StopDone; it fails with the old single read. TestNoConsoleAtLogin's CI failure is the case it fixes. Docs: DESIGN.md stop bullet, decision 0010 Update 2026-12-24, CHANGELOG stop line. Draft for the reviewer's suspected Windows sharing violation when the run removes an old stop file a reader holds open.

DoD 2: the end-to-end run in WSL could not start this session (WSL failed with Wsl/Service/E_UNEXPECTED while memory was low); CI runs them on Linux and macOS. DoD 4: no new or changed line. DoD 5: no server file is involved. AC 2 is a comment, not a test: the order of two calls in Run, which TestStopReadsSecretAfterHandshake relies on.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local stop now reads the stop file's secret after its handshake passed, so it stops a redit-local run that has only just started, or one that replaced a killed run, instead of saying the stop file cannot be read. This was the cause of a Windows CI failure in TestNoConsoleAtLogin. Nothing for the owner to try beyond the usual redit-local stop.
<!-- SECTION:FINAL_SUMMARY:END -->
