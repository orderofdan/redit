---
id: RD-1.6
title: Run the tests in WSL from Windows
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T15:02:04Z'
updated_date: '2026-12-19T15:16:52Z'
labels:
  - tooling
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The PC's WSL Ubuntu has no Go, so Linux-only code (the terminal prompt, signals, in-place writes in RD-2.3) can only be tested in CI after a push. A dev command runs go test in WSL with the Go release go.mod names, kept in .tools so nothing is installed outside the repo, Go's caches and .tools.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go run ./internal/dev wsl runs go test with the race detector on every package in WSL and reports the result, passing further arguments to go test.
- [x] #2 The Linux Go is downloaded into .tools/wsl once, at the version of go.mod's toolchain line, and its checksum is checked before it is used.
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
1. A wsl command in the dev program, Windows only: read the toolchain version from go.mod, then run a short bash script in WSL through wsl.exe from the repo's root.
2. The script downloads that Go for WSL's architecture from dl.google.com into .tools/wsl once, checks the published SHA-256, extracts it into a temporary folder and moves it into place, so an interrupted download is retried.
3. It runs go test with GOTOOLCHAIN=local, by default -race -count=1 ./..., or with the arguments given.
4. Tests with the fake runner; docs in CLAUDE.md and decision 0007.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/dev/wsl.go and scripts/wsl-test: go run ./internal/dev wsl reads go.mod's toolchain line, then runs wsl.exe --cd ROOT --exec sh scripts/wsl-test VERSION ARGS. The script fetches the Linux Go for WSL's architecture from dl.google.com into .tools/wsl/VERSION-ARCH once, checks it with the published .sha256 file (which matched go.dev's download list on 2026-12-19), extracts it into a temporary folder and moves it into place, and runs go test with GOTOOLCHAIN=local, by default -race -count=1 ./... Surprise: without --exec, wsl.exe passes the command line through a shell that splits it again, which broke an inline bash -c script, so the script is a file, and a failure no longer prints the whole script. Elsewhere than Windows the command refuses with a message (wslAvailable in the OS files). Tested: the commands and output with the fake runner, the missing toolchain line, a failing run, and the refusal off Windows; scripts/wsl-test is in the LF and executable test. Run for real twice: the first run fetched Go and passed every package in about 2 minutes 20 seconds, the second in 17 seconds. Go's build and module caches in WSL live in WSL's home, as Go's caches are allowed to. Docs: CLAUDE.md (Commands, Machines), decision 0007 (dated update). No new dependency.

Review: 1 blocker, 1 bug, 6 should-fix, 5 nice-to-have. Blocker fixed: TestWSLScript runs scripts/wsl-test with a fake curl and uname and a small Go archive, no network: fetched, checked and run with GOTOOLCHAIN=local; a second run does not fetch again; a wrong checksum fails, removes the temporary folder and installs nothing; a leftover temporary folder is replaced; an unknown machine is refused. It skips on Windows with the reason, and runs on Linux in CI and through the wsl command itself, where all four cases passed. Bug fixed: wsl.exe gets WSL_UTF8=1, so its own messages come in UTF-8, not UTF-16 (pinned in the test; not tried with a broken WSL). Should-fix done: workingFolder is reused; a missing wsl.exe gets 'Problem: WSL is not installed. Install it with wsl --install, then run go run ./internal/dev wsl again.'; the toolchain line is checked against a release pattern before it reaches the script, with pinned messages that say what to do; the script's messages start with Problem and the checksum failure says what to do next; DESIGN mentions wsl; the tests now always run with -race -count=1, then the arguments given or ./..., and CLAUDE.md says so. Nice-to-haves done: wslAvailable is in wsl_windows.go and wsl_other.go; the checksum is fetched into a variable first; decision 0007 says the checksum comes from the same server; TestWSLFailures is a named table that pins the whole output. Skipped: a per-process temporary folder name, because two wsl runs at once are not a real use and a fixed name lets the next run clean up a crashed one. Also noted in RD-2.6 how sshd will come into .tools without installing it. Definition of Done item 5 does not apply: no user's file is involved. Item 7 does not apply: developer tooling only, so CHANGELOG.md is unchanged.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
go run ./internal/dev wsl runs every package's tests with the race detector in WSL on Windows, using the Go release go.mod names, fetched once into .tools/wsl and checked against its published checksum. Further arguments narrow the run, for example go run ./internal/dev wsl -run TestX ./internal/remote.
<!-- SECTION:FINAL_SUMMARY:END -->
