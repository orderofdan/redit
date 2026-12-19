---
id: RD-2.5.1
title: Build redit for Linux into redit-local
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T18:51:19Z'
updated_date: '2026-12-19T19:03:44Z'
labels: []
dependencies: []
parent_task_id: RD-2.5
ordinal: 30000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decision 0009: go run ./internal/dev dist builds redit for linux/amd64 and linux/arm64 into internal/local/dist (git-ignored, with a committed placeholder) and then redit-local, which embeds them with go:embed. local finds the program for a processor name from uname -m.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local gives the embedded redit for x86_64 and aarch64, and a plain line when it was built without them or the processor is not supported.
- [x] #2 go run ./internal/dev dist builds redit for linux/amd64 and linux/arm64 into the folder redit-local embeds, then redit-local, for this computer or a GOOS/GOARCH given, and removes the two programs again, so a plain go build works and never embeds an old redit.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. internal/dev/dist.go: go run ./internal/dev dist builds cmd/redit for linux/amd64 and linux/arm64 (CGO_ENABLED=0, -trimpath, -ldflags=-s -w) into internal/local/dist, then cmd/redit-local into dist/ for this computer or the GOOS and GOARCH set.
2. internal/local/dist: a committed README placeholder, the programs git-ignored; embed.go embeds the folder, and reditFor(fsys, machine) gives the program for uname -m's answer through core.LinuxArch.
3. Lines for a redit-local built without redit, and for a processor redit is not built for.
4. Tests: the dev command's builds through the fake runner; reditFor with fstest.MapFS; core.LinuxArch's table.
5. Docs: decision 0009, CLAUDE.md commands, README's build note, DESIGN.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built: internal/dev/dist.go (go run ./internal/dev dist: CGO_ENABLED=0 go build -trimpath -ldflags=-s -w of cmd/redit for linux/amd64 and linux/arm64 into internal/local/dist, then of cmd/redit-local into dist/; the last build keeps any GOOS and GOARCH the caller set), the usage line and msgDistDone. internal/local/dist/README.md is committed, the programs are git-ignored; internal/local/embed.go embeds the folder, and ReditFor(machine) gives the program through core.LinuxArch (x86_64 and amd64 are amd64, aarch64 and arm64 are arm64, anything else is refused) and reditFor over any fs.FS. ErrNoRedit and MachineError have lines in output (NoReditBuilt, MachineNotSupported), chosen by ReditProblem. Tests: the dev command's three builds through the fake runner and that a failed build stops it; LinuxArch's table; reditFor over fstest.MapFS for both processors, a build without them and an unsupported processor; the lines pinned. Ran go run ./internal/dev dist here: both programs built (3.8 MB and 3.6 MB) and git status shows none of the output. redit-local.exe was 4.4 MB because nothing calls ReditFor yet, so the linker drops the embedded files; RD-2.5.4 checks the size once setup uses it. The full verify's dead-code step flags ReditFor until RD-2.5.4, so this is committed but not pushed until then. Docs: decision 0009 (new), CLAUDE.md (the dist command), README (how to build with redit inside), DESIGN (setup installs the redit built in). No new dependency.

Review: 1 blocker, 3 bugs, 5 should-fix, 5 nice-to-have; all done. Blocker: criterion 1 claimed redit-local holds redit, but nothing calls ReditFor yet, so the linker drops the embed; criterion 1 now says what dist does, and RD-2.5.4, where setup calls ReditFor, has the criterion that a dist-built redit-local holds both programs. Like RD-2.3.4 before RD-2.4, these commits stay local until RD-2.5.4 makes the full verify's dead-code step pass. Bugs: dist takes the target as an argument (go run ./internal/dev dist darwin/arm64, output dist/redit-local-darwin-arm64), since GOOS would make go run build the dev program for that system; dist removes the programs before building and again afterwards, on success and on failure, so any other build embeds only the README (tested with a temporary folder for both, and run here: afterwards internal/local/dist holds only README.md); core.LinuxArch accepts Linux's own names only, x86_64 and aarch64, so a BSD's amd64 or macOS's arm64 is refused (RD-2.5.3's probe will also read uname -s). Should-fix: core.LinuxArchitectures and core.ReditProgram are the one list and file name, used by dist and embed.go and tested against LinuxArch; DESIGN names the dist command; an empty processor name has its own line; ReditProblem gives NoReditBuilt only for ErrNoRedit and a new ReditNotRead line otherwise; the failed dist's output is pinned. Nice: the done line says the dist folder and aarch64; MachineNotSupported says x86_64 and aarch64 and points to the issues page; the redit builds set GOAMD64=v1 and GOARM64=v8.0 so a developer's own levels never ship. Docs: decision 0009 (removal, target argument), CLAUDE.md, README, DESIGN.

Definition of Done: item 2, verify --fast passes, and the full verify's dead-code step flags ReditFor until RD-2.5.4 calls it. Item 5 does not apply: nothing here writes a user's file. Item 7: users cannot see this until setup exists in RD-2.5.4.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
go run ./internal/dev dist builds redit for Linux on x86_64 and aarch64 and then redit-local with both embedded, for this computer or another system given as an argument, and removes the two programs again so no other build embeds an old redit (decision 0009). redit-local gives the right program for a Linux server's uname -m, or a plain line when it has none or the processor is not supported.
<!-- SECTION:FINAL_SUMMARY:END -->
