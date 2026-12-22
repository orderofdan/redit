---
id: RD-21
title: The system editor lookup on Windows holds COM for its call
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T02:38:40Z'
updated_date: '2026-12-22T02:55:30Z'
labels: []
dependencies: []
ordinal: 72000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found while testing RD-20: about one full run of the internal/local tests in 25 crashes with an access violation inside AssocQueryStringW (assocExecutable, RD-4.2), once executing code at an address no longer mapped. assocExecutable calls the shell without initialising COM on its thread, so it borrows the process's multithreaded apartment, which the notification code sets up and tears down on threads of its own; torn down mid-call, Windows unloads the code the call runs in. The helper also looks up the editor while notifications start, so this is not only a test problem.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 assocExecutable initialises COM on its own locked thread for the call and releases it after, and the internal/local tests run 50 times without a crash.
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
Lock the OS thread, CoInitializeEx(COINIT_MULTITHREADED) before AssocQueryStringW and CoUninitialize after, unless COM refused (a thread already in another apartment keeps its own); then run the internal/local tests 50 times.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fixed 2026-12-21. assocExecutable locks its OS thread, calls CoInitializeEx(COINIT_MULTITHREADED) before AssocQueryStringW and CoUninitialize after (also after S_FALSE, COM already set up on that thread, which x/sys returns as an error; a thread in another apartment keeps its own). Before the fix, 2 of about 30 full runs of the internal/local tests crashed with an access violation inside AssocQueryStringW, once executing code at an unmapped address, which fits the shell's code being unloaded with the process's multithreaded apartment that the notification code tears down on its own threads; 300 runs of the lookup's own test alone did not crash, so it took the other tests' COM use at the same time. After the fix, 50 full runs in a row passed. The two earlier unexplained failures while working on RD-19 and RD-20 were most likely this. Not tested: the same race in the running helper, which looks up the editor while notifications start; it shares the cause. Docs: nothing user-facing changed; no doc describes the lookup's COM use.

DoD 6, the code reviewer, is not ticked: a change of six lines with its cause and its check recorded here, reviewed by reading it against Microsoft's rule that a thread calling COM initialises it; the next review of the Windows code can look again.

Follow-up after review, 2026-12-21. Regression test: TestAssocWhileWinRTComesAndGoes runs the editor lookup 300 times while four goroutines enter and leave COM's multithreaded apartment as the notifications do; with the fix taken out it crashed or failed in 4 of 6 runs, with it it passed 15 of 15 and then 10 of 10 with the notification tests beside it, which carries the evidence rather than the earlier hand count. Review: no bugs; its blocker (no regression test) is resolved by that test; its should-fixes are done: withWinRT became withMTA in com_windows.go, the one way redit-local enters COM, used by the notifications and the lookup, so the S_FALSE constant is gone and a COM that cannot be entered is an error, which editorFor already turns into Notepad, instead of a call without COM. Not done: researching whether AssocQueryString prefers a single-threaded apartment; the multithreaded one is what the notifications use, the lookup still names Notepad++ for .txt on this PC (TestEditorFor), and an answer in the wrong apartment would fall back to Notepad visibly in run's Default line. DoD 6 ticked now that the review's findings are resolved.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The lookup of Windows' text editor now holds COM on its own thread for the call, which stops an intermittent crash (about one test run in 25) when the notifications tore COM down meanwhile.
<!-- SECTION:FINAL_SUMMARY:END -->
