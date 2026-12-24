---
id: RD-78
title: Point the Kept line and doctor's sessions line at redit-local sessions
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T08:56:26Z'
updated_date: '2026-12-24T17:38:33Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-70 review. HelperKept says where kept copies are and that they go after 14 days, and doctor says how many session folders there are; neither names redit-local sessions, which lists, reopens and removes them. Doctor's count also says session folders where redit-local sessions says sessions, so the two could share one wording.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The Kept line names redit-local sessions, in the singular for one file, pinned by tests.
- [x] #2 redit-local doctor counts kept sessions as redit-local sessions does, shares its line for none, names redit-local sessions, and is singular for one, pinned by tests.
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
Change the output lines, pin them, update docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
HelperKept ends 'removed after 14 days; redit-local sessions lists it' (them for several); DoctorSessions says 'N sessions are kept in FOLDER ...; redit-local sessions lists them, and redit-local run removes each 14 days ...', singular for one, and the same line as redit-local sessions for none (noSessions). output.IsSessionEnd still matches the Kept: prefix, so history finds the lines; TestRunHistory's test log grew from 4000 to 4600 bytes to keep its earliest end in the old part. Docs: DESIGN.md (doctor and the Sessions bullet), SECURITY.md, CHANGELOG. Review: the singular wording, the DESIGN sentence, the changelog line and a stale comment in doctor.go were fixed. verify --fast passed on Windows; the pre-push hook runs the full verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The Kept line and redit-local doctor now point at redit-local sessions, and doctor counts sessions as redit-local sessions does. Try redit-local doctor after a cancelled edit.
<!-- SECTION:FINAL_SUMMARY:END -->
