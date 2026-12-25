---
id: RD-111
title: Tests must never reach the user's own redit-local run
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T18:27:35Z'
updated_date: '2026-12-25T18:33:38Z'
labels: []
dependencies: []
ordinal: 121000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On 2026-12-25 the owner, with redit-local 0.1.0 running at login, got 'Problem: a program connected to redit-local without a key it keeps, and was refused.' during a verify run. The subtest 'editor not found' of TestDoctorProblems rewrote its settings file without the test's port, so doctor checked the default port, 23348, with the test's key, and the owner's real helper refused it and said so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 No test connects to the default port: TestDoctorProblems keeps its own port, and internal/local's TestMain listens on the default port where it is free and fails the run when a test connects to it.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, docs/SETTINGS.md, SECURITY.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Found by running each package and then each test alone while counting the refusals in the owner's redit-local log (read with redit-local log): only TestDoctorProblems/editor_not_found reached it, once per run; four refusals in all, from this session's test runs. Fixed: the subtest writes its own port into the settings it replaces. Guard: internal/local's TestMain listens on 127.0.0.1:23348 when it is free and, after the tests, fails the run with 'Problem: tests connected N times to port 23348, where the user's own redit-local run listens. Give every test a port of its own.' when any test connected; where a helper holds the port, as on this PC now, it cannot watch. Checked: without the fix, the guard failed the run in WSL with one connection; with it, internal/local caused no refusal here and passed in WSL; verify and the full WSL suite passed. Docs: .claude/rules/tests.md. DoD 5 does not apply. No CHANGELOG entry: nothing users notice.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A doctor test that dropped its own port reached the owner's real redit-local on port 23348, which refused the test's key and notified the owner. The test keeps its port now, and internal/local's tests fail if any test connects to the default port wherever it is free, as on CI.
<!-- SECTION:FINAL_SUMMARY:END -->
