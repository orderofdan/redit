---
id: RD-88
title: Settle a cut-off write's untouched files in the run that answers R
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T22:27:47Z'
updated_date: '2026-12-24T19:10:23Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found in the live RD-39 check on 2026-12-23: redit was killed while writing five files, leaving f1 written, f2 cut and f3 to f5 holding their originals. The next run asked about f1 and f2, and R put both back, but the kept copies and records of f3 to f5, about 25 MB, stayed until a third run settled them without a word. Once R or D has settled every other file of a batch, the same run could settle the files that still hold their original.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Once R or D settles every file of a session that held the edit, the same run forgets the session's files that hold their original; while one is left with Enter, they stay, tested.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
offerKept collects the looks it asks about, also those a signal skipped, and settleHeld then forgets each held file (one holding its original while another of its session held the edit) whose session has no asked file whose record is still there, so after R or D on every asked file of the session, its untouched files are settled in the same run. Enter, a failed R (the record is renamed back) and a signal leave a record, so the session stays partway. Tests: TestEditSettlesHeld (r and d leave nothing in the copies folder; Enter keeps both copies and records), TestSettleHeld (two sessions, one settled, one left). Docs: DESIGN.md (kept originals), decision 0004 (Update 2026-12-24, settling a session's untouched files in the same run), CHANGELOG. Review: no bugs; the decision Update, the wording, and the tests of the paths that keep a session open were added. verify --fast passed on Windows; the kept tests passed in WSL.

Follow-up: TestEditRemovesMade expected the untouched file's record to stay after R or D on a created file that held the edit; with RD-88 it is settled in the same run, so the test now expects it only while the created file is left with Enter. A filtered WSL run missed this before the commit; the full remote run caught it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
After you answer R or D about every file of an interrupted write that redit asks about, it also clears the kept copies of that write's untouched files in the same run.
<!-- SECTION:FINAL_SUMMARY:END -->
