---
id: RD-1.1
title: Go module and pinned tools
status: To Do
assignee: []
created_date: '2026-12-19T01:54:45Z'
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
- [ ] #1 go.mod has go 1.27.0 and toolchain go1.27.5, and the root module has no tool dependencies.
- [ ] #2 golangci-lint v2.16.0 is pinned in tools/golangci-lint/go.mod, and deadcode v0.54.0 and govulncheck v1.11.0 in tools/go.mod.
- [ ] #3 golangci-lint config verify passes for .golangci.yml.
- [ ] #4 Empty cmd/redit and cmd/redit-local programs build for linux/amd64, linux/arm64, windows/amd64, windows/arm64, darwin/amd64 and darwin/arm64.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->
