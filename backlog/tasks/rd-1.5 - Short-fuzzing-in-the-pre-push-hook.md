---
id: RD-1.5
title: Short fuzzing in the pre-push hook
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T14:20:41Z'
updated_date: '2026-12-19T14:47:30Z'
labels:
  - tooling
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 18000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RD-1.3 left short fuzzing to the pre-push hook until fuzz targets existed (docs/research/go-toolchain.md, step 9). internal/proto now has FuzzDecode and FuzzHelperHandshake. The hook should run each fuzz target briefly on the pushed commit, so a crash the seeds miss is found before CI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pre-push runs go test -run '^$' -fuzz for each fuzz target in the repo for 10 seconds, found by listing them rather than by a fixed list.
- [x] #2 A fuzz failure refuses the push and names the target and the failing input's file.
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
1. After verify passes on a pushed commit, list its fuzz targets with go test -list '^Fuzz' ./... in the worktree, and turn each package's import path into its folder.
2. Run each target with go test -run '^$' -fuzz '^Name$' -fuzztime 10s in that folder.
3. On a failure, copy the failing input from the worktree's testdata/fuzz into the same place in the working folder, refuse the push, and name the target and the saved file.
4. Tests with the fake runner; update the research notes, decision 0007 and CLAUDE.md.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/dev/fuzz.go: after verify passes on a pushed commit, the pre-push hook lists the commit's fuzz targets with go list -m and go test -list '^Fuzz' ./... in the worktree, turns each package's import path into its folder, and runs go test -run '^$' -fuzz '^Name$' -fuzztime 10s for each. On a failure it reads the 'Failing input written to' line, which go test prints with the system's separator relative to the package, copies that file from the worktree into the same place in the working folder (only under the package's testdata/fuzz, and only a local path), names it, and refuses the push. Checked the failure output in a scratch module first. Tests: target listing and commands, the saved input and messages, paths outside testdata/fuzz refused, and the pre-push flow. Docs: CLAUDE.md (Commands), docs/research/go-toolchain.md (dated update), decision 0007 (dated update). No new dependency.

Review: no blockers or bugs, 5 should-fix and 4 nice-to-have; all done. A failed copy of the failing input is now reported as a Problem line instead of being dropped, since the worktree and its copy are deleted afterwards (tested with a missing file). The test for paths outside testdata/fuzz now creates the named files, so it fails if the check goes. The pre-push script's comment mentions fuzzing. Fuzzing ends with 'OK: fuzzing of 2 targets.', so the push does not end on an unfinished-sounding line. The listing and the expected commands and output live in helpers_test.go and both tests use them. A fuzz target in the module's root package maps to '.'. The Problem line now comes before the Saved line, the output test checks its length first, and the wording reads 'Checking: FuzzDecode in internal/proto by fuzzing for 10 seconds.' The live check is the push of this commit, which runs the new hook.

Definition of Done item 5 does not apply: the hook writes no user's file. Item 7 does not apply: nothing a redit user sees changed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The pre-push hook fuzzes each fuzz target of the pushed commit for 10 seconds after verify passes, finding the targets with go test -list. A failure refuses the push, names the target, and copies the failing input into the package's testdata/fuzz in the working folder, so it can be committed with the fix.
<!-- SECTION:FINAL_SUMMARY:END -->
