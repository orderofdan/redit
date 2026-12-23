---
id: RD-56
title: Give cmd/redit tests, or record why it has none
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T17:51:33Z'
updated_date: '2026-12-23T19:10:15Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-55's review: cmd/redit has no test files, against .claude/rules/tests.md's 'Every package has tests'. Its main only parses arguments and calls internal/remote, whose tests cover the work; either test its argument handling or record the exception in tests.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cmd/redit has a test that runs main as redit and pins its exit status and output on server systems and on others.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Run the test binary as redit with --version through TestMain, and check its exit status and both outputs, with the expected result in files named for server and other systems.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
cmd/redit now has TestRunAsRedit: TestMain runs main when REDIT_TEST_AS_REDIT is set, and the test runs the test binary itself as redit --version, checking the exit status, standard output and standard error exactly. run_unix_test.go and run_other_test.go hold the expected result, paired with run_unix.go and run_other.go, so no file checks runtime.GOOS. On a server system --version returns before redit opens /dev/tty or reads HOME, so the test touches nothing outside its process. Tested: verify passed (10 checks, then --fast after the review's changes), the test passed on Windows and in WSL; macOS and FreeBSD run it in CI (the FreeBSD job already tests ./cmd/redit/...). Review: no blockers or bugs; applied errors.AsType, t.Parallel, the file names and these notes; did not add a prefix check on the version line, because the expected line is built by output.Version, whose wording internal/output's tests pin, and a check of it here would only repeat them. Docs: nothing affected; tests.md's 'Every package has tests' now holds for cmd/redit without an exception, and users see no change, so CHANGELOG.md is unchanged.

DoD 7 (CHANGELOG): not ticked, because the change is a test only and users notice nothing.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
cmd/redit has a test that runs it as redit --version and pins its exit status and output on server systems (0 and the version line) and on others (1 and the line saying redit runs on servers only). Nothing for the owner to try.
<!-- SECTION:FINAL_SUMMARY:END -->
