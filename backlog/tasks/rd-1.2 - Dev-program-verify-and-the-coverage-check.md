---
id: RD-1.2
title: 'Dev program: verify and the coverage check'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:54:46Z'
updated_date: '2026-12-19T02:58:17Z'
labels:
  - tooling
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Write internal/dev with verify (the steps in docs/research/go-toolchain.md, in order, stopping at the first failure with a plain message) and a coverage check that holds internal/core and internal/proto to 90 percent. Tools are built once into .tools/bin and rebuilt when their go.sum changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go run ./internal/dev verify runs module hygiene, format, lint for windows, linux and darwin, builds for six targets, tests with coverage, the race detector, deadcode per OS and govulncheck, and its last line is the verdict.
- [x] #2 verify --fast skips the race detector, deadcode and govulncheck.
- [x] #3 A missing C compiler makes the race step fail with a message that says so, never a silent skip.
- [x] #4 deadcode findings fail verify even though deadcode itself exits 0.
- [x] #5 Every message the dev program prints is pinned by a test.
- [x] #6 verify runs golangci-lint config verify and checks the go and toolchain lines and the three tool pins.
- [x] #7 A test lints fixture packages and confirms that depguard rejects os in core and proto, forbidigo rejects printing outside output, and the helper-process pattern in a test file passes.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. internal/dev as a main package: a thin main, a command runner behind a small interface, and one list of checks run in order, stopping at the first failure; the last line is the verdict.
2. Checks: pinned tools (built into .tools/bin when the tool modules change), module files (tidy -diff, go mod verify, matching go and toolchain lines, the right tools in each tool module, none in the root), lint configuration, formatting, lint per OS, builds for six targets, tests with coverage and the race detector (after checking for a C compiler), the coverage minimum for internal/core and internal/proto, dead code per OS, vulnerabilities.
3. --fast drops the race detector, dead code and vulnerabilities.
4. Every message in one file, pinned by tests; tests use a fake runner and temporary folders.
5. A lint-rules test that lints a fixture module with the repo's .golangci.yml.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built internal/dev as a main package: a thin main, a runner interface for programs (tests use a fake), one ordered list of checks, and every printed line in messages.go. verify stops at the first failure, prints the tool's output, and ends with a verdict line; Ctrl+C ends with a Cancelled verdict. The pinned tools are built into .tools/bin when a tool is missing or the tool modules' go.mod or go.sum changed (a stamp file), and the first build prints a Building line because it takes a minute or two.

Decisions (recorded in decision 0007 and a dated note in docs/research/go-toolchain.md): tests and the race detector run in one go test call; the pins check compares the modules with each other and with one table of tools, so no version is written twice; deadcode counts a function as dead only when every system that compiles its file reports it; the race detector's compiler check runs on Windows and Linux only, because macOS needs no C compiler since Go 1.20; programs' stderr is kept out of parsed output and shown on failure; output names programs by file name, not full path, because a path is long to hear.

Tested: go test passes with 97 percent coverage of internal/dev; lint is clean for windows, linux and darwin; the real verify passes (10 checks, about 50 seconds) and verify --fast passes (8 checks). A misformatted probe file made verify print 'Problem: formatting failed.', the diff, and 'Problem: verify stopped at formatting.'. Running the real deadcode on a probe x_linux.go file confirmed it reports the function only for GOOS=linux and prints backslash paths on Windows, which the new rule and path conversion handle. TestLintRules lints testdata/lintrules with the repo's .golangci.yml and expects exactly: depguard in internal/core and internal/proto, forbidigo in internal/remote, and nothing for the helper-process test.

Review: no blockers; 2 bugs, 10 should-fix and 7 nice-to-have findings. All were fixed except the shared tools folder for pre-push worktrees, which is noted in RD-1.3. The bugs were deadcode missing dead functions in OS-named files, and coverage percentages rounding up to the minimum.

Docs updated: CLAUDE.md (verify command, race detector gotcha), the finish-task skill (no fallback for a missing verify), decision 0007 (dated update), docs/research/go-toolchain.md (dated note), .gitignore comment. README and DESIGN needed no change.

Definition of Done: items 4, 5 and 7 do not apply, because the dev program is a developer tool; nothing redit prints and no server file is involved, and users notice no change. Its own messages still follow the status-word rule and are pinned by tests.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
go run ./internal/dev verify now runs every check in order and ends with one verdict line; --fast skips the race detector, dead code and vulnerabilities. Try it from the repo's root: the first run builds the pinned tools, later full runs take about 50 seconds.
<!-- SECTION:FINAL_SUMMARY:END -->
