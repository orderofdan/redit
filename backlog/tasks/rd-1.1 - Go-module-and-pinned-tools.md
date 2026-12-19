---
id: RD-1.1
title: Go module and pinned tools
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:54:45Z'
updated_date: '2026-12-19T02:03:07Z'
labels:
  - tooling
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Create the module github.com/orderofdan/redit with go 1.27.0 and toolchain go1.27.5, pin golangci-lint v2.16.0 alone in tools/golangci-lint and deadcode and govulncheck in tools, and add .golangci.yml from docs/research/go-toolchain.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go.mod has go 1.27.0 and toolchain go1.27.5, and the root module has no tool dependencies.
- [x] #2 golangci-lint v2.16.0 is pinned in tools/golangci-lint/go.mod, and deadcode v0.54.0 and govulncheck v1.11.0 in tools/go.mod.
- [x] #3 golangci-lint config verify passes for .golangci.yml.
- [x] #4 Empty cmd/redit and cmd/redit-local programs build for linux/amd64, linux/arm64, windows/amd64, windows/arm64, darwin/amd64 and darwin/arm64.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. go mod init github.com/orderofdan/redit and set go 1.27.0 and toolchain go1.27.5.
2. Create tools/golangci-lint/go.mod with golangci-lint v2.16.0 as its only tool, and tools/go.mod with deadcode v0.54.0 and govulncheck v1.11.0.
3. Add .golangci.yml from docs/research/go-toolchain.md with the real module path.
4. Add minimal cmd/redit and cmd/redit-local programs.
5. Check: golangci-lint config verify, lint for each OS, and builds for the six targets.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Created go.mod (go 1.27.0, toolchain go1.27.5), tools/golangci-lint/go.mod with golangci-lint v2.16.0 alone (it keeps x/tools v0.53.0 as released), and tools/go.mod with deadcode v0.54.0 and govulncheck v1.11.0. tools/go.mod has 'ignore ./backlog' so Go does not walk Backlog.md's node_modules. Added .golangci.yml from docs/research/go-toolchain.md, with internal/proto added to the purity rule as the design requires.

Checks run on the Windows PC: golangci-lint config verify passed; lint for GOOS windows, linux and darwin passed; golangci-lint fmt --diff was clean; CGO_ENABLED=0 go build ./... passed for linux/amd64, linux/arm64, windows/amd64, windows/arm64, darwin/amd64 and darwin/arm64; go mod tidy -diff was clean in all three modules; deadcode and govulncheck built into .tools/bin.

Review: no blockers or bugs; four should-fix and five nice-to-have findings, all fixed. The fixes let test files and internal/testutil exit and write to stdout for the helper-process fake editor, forbid log and slog output outside internal/output, keep revive's deep-exit check in main.go so only func main exits, forbid runtime.GOOS outside OS-named files, narrow the output package's exemption so it still may not exit, and record the changes in decision 0007. Each changed rule was confirmed with throwaway probe files, deleted afterwards: os.Exit in a helper of main.go and in internal/output was reported, log.Println and runtime.GOOS in an ordinary file were reported, and the fake-editor test and a _linux.go file using runtime.GOOS passed.

Definition of Done: the acceptance criteria are configuration checks done by the commands above; RD-1.2's verify will run them automatically (module hygiene, config, lint per OS, six builds), so item 1 is met through those commands and becomes automated there. Item 2 does not apply yet because internal/dev arrives in RD-1.2. Docs: decision 0007 got a dated Update section; README, CLAUDE.md, DESIGN and the rules needed no change. Items 4, 5 and 7 do not apply: nothing user-facing exists yet. Suggested follow-ups from the review are added to RD-1.2.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The Go module now pins go1.27.5, and golangci-lint, deadcode and govulncheck are pinned in their own modules under tools/. The lint configuration enforces the owner's rules: duplication, function size and nesting, pure core and proto packages, output only through internal/output, exits only in main, and OS checks only in OS-named files. Nothing for the owner to try yet; verify arrives in RD-1.2.
<!-- SECTION:FINAL_SUMMARY:END -->
